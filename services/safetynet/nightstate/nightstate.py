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
class Terminal:
    """Independent full-suite completion record with its executed attempt inventory."""
    binding: Binding
    minute: int
    attempts: frozenset[tuple[str, int]]


@dataclass(frozen=True)
class Status:
    state: str
    alert_minute: int | None
    final_hits: int | None
    final_misses: int | None
    observed_hits: int
    observed_misses: int


def _valid_attempt(attempt: int) -> bool:
    # True and 1.0 compare equal to 1 in attempt keys.
    return type(attempt) is int and attempt > 0


def evaluate(binding: Binding, suite: frozenset[str], selected: frozenset[str],
             deadline: int, minute: int, snapshots: tuple[Snapshot, ...],
             terminal: Terminal | None = None) -> Status:
    """Reconcile received attempts with an independently supplied terminal record."""
    if not suite or not selected <= suite or min(deadline, minute) < 0:
        raise ValueError("expected a nonempty suite, selected subset and nonnegative minutes")

    attempts = {}
    first_seen = {}
    received = False
    for snapshot in snapshots:
        if snapshot.binding != binding or snapshot.minute > minute:
            continue
        if snapshot.minute < 0:
            raise ValueError("negative arrival minute")
        received = True
        for result in snapshot.results:
            if (result.test not in suite or not _valid_attempt(result.attempt)
                    or result.outcome not in {"pass", "fail"}):
                raise ValueError("invalid test result in bound snapshot")
            key = (result.test, result.attempt)
            attempts.setdefault(key, set()).add(result.outcome)
            first_seen[key] = min(first_seen.get(key, snapshot.minute), snapshot.minute)

    failures = [test for (test, _), outcomes in attempts.items() if outcomes == {"fail"}]
    hits = sum(test in selected for test in failures)
    misses = len(failures) - hits
    if terminal and terminal.binding == binding and terminal.minute <= minute:
        if terminal.minute < 0:
            raise ValueError("negative terminal arrival minute")
        received = True
        if (all(_valid_attempt(attempt) for _, attempt in terminal.attempts)
                and terminal.attempts == attempts.keys()
                and {test for test, _ in terminal.attempts} == suite
                and all(len(outcomes) == 1 for outcomes in attempts.values())):
            first_complete = max(terminal.minute, max(first_seen.values()))
            late = first_complete > deadline
            return Status("complete-late" if late else "complete", deadline if late else None,
                          hits, misses, hits, misses)

    due = minute >= deadline
    state = "incomplete" if received else ("missing" if due else "pending")
    return Status(state, deadline if due else None, None, None, hits, misses)
