"""Invented full runs for a two-test suite. No external test code is executed."""
from dataclasses import replace
from math import isfinite

import pytest

from risk_model import Change, FullRun, FullSuite, Model, _features, train

A, B = SUITE = ("tests/test_math.py::test_add", "tests/test_text.py::test_trim")


def change(i):
    return Change(100 * i, ("math.py" if i % 2 else "text.py",),
                  i + 1, "human" if i % 2 else "agent")


def history():
    return [FullRun(change(i), 100 * i + 10, {A: bool(i % 2), B: not i % 2})
            for i in range(1, 13)]


# Full-suite outcomes and serial test durations (seconds), withheld from training.
HOLDOUT = [(change(13), {A: (True, 12), B: (False, 18)}),
           (change(14), {A: (True, 14), B: (True, 16)})]


def test_frozen_replay():
    first, second = (train(history(), SUITE) for _ in range(2))
    assert isinstance(first, Model)
    for item, outcomes in HOLDOUT:
        scores = first.score(item, SUITE)
        assert scores == second.score(item, SUITE)
        assert {s.test_id for s in scores} == set(outcomes)
        assert all(0 <= s.failure_score <= 1 for s in scores)
        print(item.at, scores)
        # Evaluation-only budget of one test, exact ID breaks ties.
        selected = min(scores, key=lambda s: (-s.failure_score, s.test_id)).test_id
        expected = A if item.at == 1300 else B
        assert selected == expected
        misses = [t for t, (failed, _) in outcomes.items() if failed and t != selected]
        assert misses == ([] if item.at == 1300 else [A])
        assert sum(s for _, s in outcomes.values()) == 30
        assert outcomes[selected][1] == (12 if item.at == 1300 else 16)


def test_model_score_audit_reason():
    suite = ("case::check[value / α]", "case::check[value / Α]")
    runs = [replace(run, failed=dict(zip(suite, (run.failed[A], run.failed[B]))))
            for run in history()]
    model = train(runs, suite)
    assert isinstance(model, Model)

    def audit_rows(result):
        if isinstance(result, FullSuite):
            return []
        return [{"test_id": s.test_id, "reason": {"rule": "model_score", "score": s.failure_score}}
                for s in result]

    scores = model.score(change(13), suite)
    assert not isinstance(scores, FullSuite)
    rows = audit_rows(scores)
    assert [row["test_id"] for row in rows] == list(suite)
    for row in rows:
        value = row["reason"]["score"]
        assert type(value) is float and isfinite(value) and 0 <= value <= 1
    # Reordering candidates must keep the learned value attached to the same ID.
    assert rows[0]["reason"]["score"] > rows[1]["reason"]["score"]
    assert audit_rows(model.score(change(13), suite[::-1])) == rows[::-1]

    fallback = model.score(change(13), suite[:1])
    assert isinstance(fallback, FullSuite)
    assert audit_rows(fallback) == []


def test_feature_values_and_temporal_boundary():
    runs = history()
    assert _features(change(13), runs, SUITE).tolist() == [
        [1, 190, 14, 1, 0, 90], [0, 90, 14, 1, 0, 90]]
    assert _features(change(2), [], SUITE)[0].tolist() == [-1, -1, 3, 1, 1, -1]
    model = train(runs, SUITE)
    before = model.score(change(13), SUITE)
    runs[-1].failed[A] = True
    assert model.score(change(13), SUITE) == before
    for invalid, suite in [(change(12), SUITE), (change(13), (A,)),
                           (change(13), (A, A)), (replace(change(13), lines=-1), SUITE)]:
        assert isinstance(model.score(invalid, suite), FullSuite)


@pytest.mark.parametrize("runs", [[], history()[:1], history()[::-1],
                                  [replace(r, failed={A: False, B: False}) for r in history()],
                                  [replace(history()[0], failed={A: True})]])
def test_unusable_training_requires_full_suite(runs):
    assert isinstance(train(runs, SUITE), FullSuite)


def test_bad_predictions_are_atomic(monkeypatch):
    model = train(history(), SUITE)
    for invalid in [[0.4, float("nan")], [0.4]]:
        monkeypatch.setattr(model._booster, "predict", lambda *a, **kw: invalid)
        assert isinstance(model.score(change(13), SUITE), FullSuite)
