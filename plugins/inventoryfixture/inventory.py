"""Offline fake runner discovery with a separately authored case manifest."""

from dataclasses import dataclass


@dataclass(frozen=True)
class Discovery:
    distinct_cases: int
    complete: bool


def discover(expected, reports, *, finished):
    """Compare (stable case, literal runner ID) reports with the expected mapping."""
    cases = set()
    ids = set()
    observed = {}
    valid = finished is True
    for case, runner_id in reports:
        if not case or not runner_id:
            valid = False
            continue
        if case in cases or runner_id in ids:
            valid = False
        cases.add(case)
        ids.add(runner_id)
        observed[case] = runner_id

    return Discovery(len(cases), valid and expected is not None and observed == expected)
