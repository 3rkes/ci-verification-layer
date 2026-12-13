"""Single-repository synthetic replay. Times are ticks on one fixture clock."""
from typing import NamedTuple


class Evidence(NamedTuple):
    pr: int
    occurrence: str
    available: int
    test: str
    failed: bool


class Decision(NamedTuple):
    pr: int
    sealed_at: int
    inventory: tuple
    training: tuple
    # (test, selected, reason), in canonical inventory order
    choices: tuple


def seal(pr, tick, inventory, training):
    tests = tuple(sorted(inventory))
    rows = tuple(sorted(training))
    if not tests or len(tests) != len(set(tests)):
        raise ValueError("ambiguous inventory")
    if any(row.pr == pr for row in rows):
        raise ValueError("scored PR in training")
    if any(row.available >= tick for row in rows):
        raise ValueError("training unavailable before seal")
    if len({(row.pr, row.occurrence) for row in rows}) != len(rows):
        raise ValueError("ambiguous training occurrence")

    choices = []
    for test in tests:
        failures = [r for r in rows if r.test == test and r.failed]
        if failures:
            source = max(failures, key=lambda r: (r.available, r.pr, r.occurrence))
            choices.append((test, True, ("prior failure", source.pr, source.occurrence)))
        else:
            choices.append((test, False, ("no prior failure",)))
    return Decision(pr, tick, tests, rows, tuple(choices))


class FullRun(NamedTuple):
    pr: int
    run: str
    attempt: int
    started: int
    reported: int
    # Each row has an original occurrence ID, a test name and its outcome.
    rows: tuple


def misses(decision, report):
    if decision.pr != report.pr or not decision.sealed_at < report.started <= report.reported:
        raise ValueError("report outside decision scope or chronology")
    if {test for _, test, _ in report.rows} != set(decision.inventory):
        raise ValueError("incomplete or foreign inventory")
    if len({occ for occ, _, _ in report.rows}) != len(report.rows):
        raise ValueError("ambiguous report occurrence")
    if any(outcome not in ("pass", "fail") for _, _, outcome in report.rows):
        raise ValueError("unknown outcome")
    skipped = {test for test, selected, _ in decision.choices if not selected}
    return tuple(sorted((report.pr, report.run, report.attempt, occ, test)
                        for occ, test, outcome in report.rows
                        if outcome == "fail" and test in skipped))
