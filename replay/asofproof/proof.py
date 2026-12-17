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


def _require_pr(pr):
    if type(pr) is not int or pr < 1:
        raise ValueError("PR must be a positive integer")


def _require_tick(tick):
    if type(tick) is not int:
        raise ValueError("tick must be an integer")


def _require_test_name(test):
    if type(test) is not str or not test.strip():
        raise ValueError("test name must be a nonblank string")


def _require_training_row(row):
    _require_pr(row.pr)
    _require_occurrence_id(row.occurrence)
    _require_tick(row.available)
    _require_test_name(getattr(row, "test", None))
    if type(getattr(row, "failed", None)) is not bool:
        raise ValueError("training outcome must be a boolean")


def seal(pr, tick, inventory, training):
    _require_pr(pr)
    _require_tick(tick)
    tests = list(inventory)
    for test in tests:
        _require_test_name(test)
    rows = list(training)
    for row in rows:
        _require_training_row(row)
    tests = tuple(sorted(tests))
    rows.sort()
    rows = tuple(rows)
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


class OccurrenceLedger(NamedTuple):
    """Outcome-free schedule sealed independently of the reported rows."""
    pr: int
    run: str
    attempt: int
    sealed_at: int
    occurrences: frozenset[tuple[str, str]]


def _require_occurrence_id(occ):
    if type(occ) is not str or not occ.strip():
        raise ValueError("occurrence ID must be a nonblank string")


def misses(decision, report, ledger):
    canonical = seal(decision.pr, decision.sealed_at, decision.inventory, decision.training)
    if decision.choices != canonical.choices:
        raise ValueError("choices inconsistent with seal inputs")
    for record in (report, ledger):
        _require_pr(record.pr)
    for tick in (ledger.sealed_at, report.started, report.reported):
        _require_tick(tick)
    for run in (report.run, ledger.run):
        if type(run) is not str or not run.strip():
            raise ValueError("run ID must be a nonblank string")
    for attempt in (report.attempt, ledger.attempt):
        if type(attempt) is not int or attempt < 1:
            raise ValueError("attempt must be a positive integer")
    if decision.pr != report.pr or not decision.sealed_at < report.started <= report.reported:
        raise ValueError("report outside decision scope or chronology")
    if (ledger.pr, ledger.run, ledger.attempt) != (report.pr, report.run, report.attempt):
        raise ValueError("report outside ledger scope")
    if ledger.sealed_at >= report.started:
        raise ValueError("ledger must precede the run")
    for occ, test in ledger.occurrences:
        _require_occurrence_id(occ)
        _require_test_name(test)
    for occ, test, _ in report.rows:
        _require_occurrence_id(occ)
        _require_test_name(test)
    observed = frozenset((occ, test) for occ, test, _ in report.rows)
    if observed != ledger.occurrences:
        raise ValueError("incomplete or foreign occurrence ledger")
    if {test for _, test, _ in report.rows} != set(canonical.inventory):
        raise ValueError("incomplete or foreign inventory")
    if len({occ for occ, _, _ in report.rows}) != len(report.rows):
        raise ValueError("ambiguous report occurrence")
    if any(outcome not in ("pass", "fail") for _, _, outcome in report.rows):
        raise ValueError("unknown outcome")
    skipped = {test for test, selected, _ in canonical.choices if not selected}
    return tuple(sorted((report.pr, report.run, report.attempt, occ, test)
                        for occ, test, outcome in report.rows
                        if outcome == "fail" and test in skipped))
