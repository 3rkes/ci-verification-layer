"""Render the fixed, single-repository safety-net scenario as JSON Lines."""

import json

TESTED = "a" * 40
CULPRIT = "b" * 40
TEST = "synthetic/test_total"


def payloads(attempts, overdue_nights):
    seen = set()
    for run, attempt, tested, test, selected, outcome, culprit in attempts:
        occurrence = (run, attempt, tested, test)
        if selected or outcome != "failed" or occurrence in seen:
            continue
        seen.add(occurrence)
        yield dict(kind="confirmed_miss", run=run, attempt=attempt,
                   tested_sha=tested, test=test, attribution=(
                       "pending" if culprit is None else "resolved"),
                   culprit_sha=culprit)
    for night in dict.fromkeys(overdue_nights):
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
