"""Render the fixed, single-repository safety-net scenario as JSON Lines."""

import json
import re
from datetime import date

TESTED = "a" * 40
CULPRIT = "b" * 40
TEST = "synthetic/test_total"


def valid_sha(value):
    return (isinstance(value, str)
            and re.fullmatch(r"[0-9a-f]{40}", value)
            and value != "0" * 40)


def valid_night(value):
    if not isinstance(value, str):
        return False
    try:
        return date.fromisoformat(value).isoformat() == value
    except ValueError:
        return False


def payloads(attempts, overdue_nights):
    by_occurrence = {}
    for row in attempts:
        if not isinstance(row, (tuple, list)) or len(row) != 7:
            yield dict(kind="rejected_row", reason="invalid_occurrence")
            continue
        run, attempt, tested, test, selected, outcome, culprit = row
        if outcome != "failed":
            continue
        if type(selected) is not bool:
            yield dict(kind="rejected_row", reason="invalid_selection")
            continue
        if selected:
            continue
        if type(attempt) is not int or attempt < 1:
            yield dict(kind="rejected_row", reason="invalid_attempt")
            continue
        if not (isinstance(run, str) and run.strip()
                and isinstance(test, str) and test.strip()
                and valid_sha(tested)):
            yield dict(kind="rejected_row", reason="invalid_occurrence")
            continue
        occurrence = (run, attempt, tested, test)
        culprits = by_occurrence.setdefault(occurrence, set())
        if culprit is not None:
            # Missing evidence is neutral. Malformed evidence blocks resolution.
            culprits.add(culprit if valid_sha(culprit) else None)

    for (run, attempt, tested, test), culprits in by_occurrence.items():
        culprit = next(iter(culprits)) if len(culprits) == 1 else None
        yield dict(kind="confirmed_miss", run=run, attempt=attempt,
                   tested_sha=tested, test=test, attribution=(
                       "pending" if culprit is None else "resolved"),
                   culprit_sha=culprit)

    seen = set()
    for night in overdue_nights:
        if not valid_night(night):
            yield dict(kind="rejected_row", reason="invalid_night")
            continue
        if night in seen:
            continue
        seen.add(night)
        yield dict(kind="missing_night", night=night, evidence="overdue",
                   misses=None)


if __name__ == "__main__":
    first = ("night-1", 1, TESTED, TEST, False, "failed", CULPRIT)
    retry = ("night-1", 2, TESTED, TEST, False, "failed", None)
    controls = [
        ("night-1", 1, TESTED, "synthetic/test_hit", True, "failed", None),
        ("night-1", 1, TESTED, "synthetic/test_pass", False, "passed", None),
    ]
    for alert in payloads([first, first, retry, *controls], ["2026-01-02"]):
        print(json.dumps(alert, sort_keys=True))
