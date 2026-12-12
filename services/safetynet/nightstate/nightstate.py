"""Evaluate synthetic nightly result snapshots at an explicit elapsed minute."""
from dataclasses import dataclass


@dataclass(frozen=True)
class Binding:
    revision: str
    run: str
    window: str

    def __post_init__(self):
        if not all((self.revision, self.run, self.window)):
            raise ValueError("revision, run and window must each identify the expected run")


@dataclass(frozen=True)
class Result:
    test: str
    attempt: int
    outcome: str


@dataclass(frozen=True)
class Snapshot:
    binding: Binding
    minute: int
    results: tuple[Result, ...]


@dataclass(frozen=True)
class Status:
    state: str
    alert_minute: int | None
    final_hits: int | None
    final_misses: int | None
    observed_hits: int
    observed_misses: int


def evaluate(binding: Binding, suite: frozenset[str], selected: frozenset[str],
             deadline: int, minute: int, snapshots: tuple[Snapshot, ...]) -> Status:
    """Count unique failed attempts and find the first full snapshot available by minute."""
    if not suite or not selected <= suite or min(deadline, minute) < 0:
        raise ValueError("expected a nonempty suite, selected subset and nonnegative minutes")

    attempts = {}
    first_complete = None
    received = False
    for snapshot in snapshots:
        if snapshot.binding != binding or snapshot.minute > minute:
            continue
        if snapshot.minute < 0:
            raise ValueError("negative arrival minute")
        received = True
        covered = set()
        for result in snapshot.results:
            if (result.test not in suite or result.attempt < 1
                    or result.outcome not in {"pass", "fail"}):
                raise ValueError("invalid test result in bound snapshot")
            key = (result.test, result.attempt)
            if attempts.setdefault(key, result.outcome) != result.outcome:
                raise ValueError("conflicting outcomes for the same test attempt")
            covered.add(result.test)
        if covered == suite and (first_complete is None or snapshot.minute < first_complete):
            first_complete = snapshot.minute

    failures = [test for (test, _), outcome in attempts.items() if outcome == "fail"]
    hits = sum(test in selected for test in failures)
    misses = len(failures) - hits
    if first_complete is not None:
        late = first_complete > deadline
        return Status("complete-late" if late else "complete", deadline if late else None,
                      hits, misses, hits, misses)

    due = minute >= deadline
    state = "incomplete" if received else ("missing" if due else "pending")
    return Status(state, deadline if due else None, None, None, hits, misses)
