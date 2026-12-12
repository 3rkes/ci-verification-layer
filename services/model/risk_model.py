"""Offline, single-repository scoring for a fixed suite of exact runner IDs."""
from dataclasses import dataclass
from math import isfinite

import lightgbm as lgb
import numpy as np


@dataclass(frozen=True)
class Change:
    at: int  # Unix seconds at prediction time
    files: tuple[str, ...]
    lines: int  # additions plus deletions
    author: str


@dataclass(frozen=True)
class FullRun:
    change: Change
    completed: int
    failed: dict[str, bool]  # exhaustive outcomes from one full suite


@dataclass(frozen=True)
class Score:
    test_id: str
    failure_score: float


@dataclass(frozen=True)
class FullSuite:
    reason: str


FEATURES = ["file_failure_rate", "since_failure_s", "lines", "files_touched",
            "agent_author", "since_full_run_s"]


def _names(values):
    return (isinstance(values, tuple) and bool(values)
            and all(isinstance(x, str) and x.strip() for x in values)
            and len(set(values)) == len(values))


def _features(change, history, suite):
    if (type(change.at) is not int or change.at < 0 or not _names(change.files)
            or type(change.lines) is not int or change.lines < 0
            or change.author not in ("human", "agent")):
        raise ValueError("invalid change metadata")
    if history and change.at <= history[-1].completed:
        raise ValueError("history must be complete before prediction")
    matched = [r for r in history if set(change.files).intersection(r.change.files)]
    rows = []
    for test in suite:
        latest = next((r.completed for r in reversed(history) if r.failed[test]), None)
        rows.append([sum(r.failed[test] for r in matched) / len(matched) if matched else -1,
                     change.at - latest if latest is not None else -1, change.lines,
                     len(change.files), int(change.author == "agent"),
                     change.at - history[-1].completed if history else -1])
    matrix = np.asarray(rows, dtype=np.float64)
    if not np.isfinite(matrix).all():
        raise ValueError("nonfinite features")
    return matrix


@dataclass(frozen=True)
class Model:
    _booster: lgb.Booster
    _history: tuple[FullRun, ...]
    _suite: tuple[str, ...]

    def score(self, change, candidates):
        """Return all reasons atomically, or require a full run."""
        try:
            if not _names(candidates) or set(candidates) != set(self._suite):
                raise ValueError("unknown or incomplete suite")
            matrix = _features(change, self._history, candidates)
            values = self._booster.predict(matrix, num_threads=1)
            reasons = tuple(Score(test, float(v)) for test, v in
                            zip(candidates, values, strict=True))
            if not all(isfinite(s.failure_score) and 0 <= s.failure_score <= 1
                       for s in reasons):
                raise ValueError("invalid model output")
            return reasons
        except Exception as exc:
            return FullSuite(str(exc))


def train(runs, suite):
    """Fit chronologically on completed full runs supplied for one repository."""
    try:
        if not _names(suite):
            raise ValueError("invalid suite")
        history, matrices, labels = [], [], []
        for run in runs:
            if (type(run.completed) is not int or run.completed < run.change.at
                    or set(run.failed) != set(suite)
                    or any(type(v) is not bool for v in run.failed.values())):
                raise ValueError("invalid full-run outcomes")
            matrices.append(_features(run.change, history, suite))
            labels.extend(run.failed[t] for t in suite)
            history.append(FullRun(run.change, run.completed, dict(run.failed)))
        if len(history) < 2 or len(set(labels)) < 2:
            raise ValueError("need multiple full runs and both outcomes")
        data = lgb.Dataset(np.vstack(matrices), label=np.asarray(labels, dtype=int),
                           feature_name=FEATURES)
        booster = lgb.train(dict(objective="binary", deterministic=True, seed=17,
                                 force_col_wise=True, num_threads=1, verbosity=-1,
                                 min_data_in_leaf=1, min_data_in_bin=1, num_leaves=4),
                            data, num_boost_round=20)
        if booster.num_trees() == 1 and booster.feature_importance().sum() == 0:
            raise ValueError("insufficient signal to score")
        return Model(booster, tuple(history), suite)
    except Exception as exc:
        return FullSuite(str(exc))
