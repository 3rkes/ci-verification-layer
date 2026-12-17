"""Offline oracle for the repository-owned, single-test lineage controls."""

from dataclasses import dataclass, replace
from typing import NamedTuple


class Scope(NamedTuple):
    repo: str
    decision: str
    head: str
    run: str
    run_attempt: int


@dataclass(frozen=True)
class Row:
    scope: Scope
    test: str
    retry: int
    outcome: str


def positive_identity(value):
    return type(value) is int and value > 0


@dataclass
class LowerBound:
    misses: set


def compare(expected, selected, rows, complete):
    """Return an exact set, a nonempty lower bound, or None if unknown."""
    if selected is None or rows is None:
        return None
    if not isinstance(expected, Scope) or not positive_identity(expected.run_attempt):
        return None
    executions = {}
    conflicts = set()
    for row in rows:
        if (not isinstance(row, Row) or not isinstance(row.scope, Scope)
                or not positive_identity(row.scope.run_attempt) or row.scope != expected
                or not isinstance(row.test, str) or not row.test
                or not positive_identity(row.retry) or row.outcome not in ("passed", "failed")):
            complete = False
            continue
        key = (row.scope, row.test, row.retry)
        if executions.setdefault(key, row.outcome) != row.outcome:
            complete = False
            conflicts.add(key)
    misses = {key for key, result in executions.items()
              if result == "failed" and key not in conflicts and key[1] not in selected}
    if complete:
        return misses
    return LowerBound(misses) if misses else None


def main():
    scope = Scope("fixture/repo", "decision-1", "a" * 40, "full-7", 1)
    first = Row(scope, "suite/test", 1, "failed")
    retry = replace(first, retry=2)
    one = (scope, first.test, 1)
    two = (scope, first.test, 2)
    controls = [
        ("stale head", [replace(first, scope=scope._replace(head="b" * 40))], None),
        ("wrong run", [first, replace(first, scope=scope._replace(run="full-8"))], LowerBound({one})),
        ("wrong run attempt", [replace(first, scope=scope._replace(run_attempt=2))], None),
        ("wrong repository", [replace(first, scope=scope._replace(repo="fixture/other"))], None),
        ("wrong decision", [replace(first, scope=scope._replace(decision="decision-2"))], None),
        ("repeat delivery", [first, first], {one}),
        ("distinct failed retry", [first, retry, retry], {one, two}),
        ("conflicting repeat", [first, replace(first, outcome="passed")], None),
        ("conflict leaves independent retry", [first, retry, replace(first, outcome="passed")],
         LowerBound({two})),
        ("malformed first", [None, first, first, retry], LowerBound({one, two})),
        ("malformed last", [retry, first, first, None], LowerBound({one, two})),
        ("invalid outcome beside pass", [replace(first, outcome="passed"),
                                         replace(retry, outcome="invalid")], None),
        ("missing report", None, None),
        ("verified empty", [], set()),
        ("passing retry keeps original failure", [first, replace(retry, outcome="passed")], {one}),
        ("complete pass", [replace(first, outcome="passed")], set()),
    ]
    for name, rows, wanted in controls:
        check(name, compare(scope, set(), rows, True), wanted)
    check("incomplete report", compare(scope, set(), [first], False), LowerBound({one}))
    check("incomplete empty report", compare(scope, set(), [], False), None)
    opaque = replace(first, test=" suite/test ")
    check("opaque omitted failure", compare(scope, {first.test}, [first, opaque, None], True),
          LowerBound({(scope, opaque.test, 1)}))
    check("missing selection", compare(scope, None, [first], True), None)
    check("selected failure", compare(scope, {first.test}, [first], True), set())

    class IntSubclass(int):
        pass

    for value in (True, False, 1.0, 1.5, "1", None, 0, -1, IntSubclass(1)):
        label = f"{type(value).__name__} {value!r}"
        bad_scope = scope._replace(run_attempt=value)
        bad_attempt = replace(first, scope=bad_scope)
        check(f"expected attempt {label}", compare(bad_scope, set(), [], True), None)
        check(f"matching invalid attempts {label}",
              compare(bad_scope, set(), [bad_attempt], True), None)
        for field, malformed in (("attempt", bad_attempt), ("retry", replace(first, retry=value))):
            for order, rows in (("alone", [malformed]), ("first", [malformed, first]),
                                ("last", [first, malformed])):
                wanted = None if order == "alone" else LowerBound({one})
                check(f"invalid {field} {label} {order}", compare(scope, set(), rows, True), wanted)


def check(name, actual, wanted):
    if actual != wanted:
        raise AssertionError(f"{name}: expected {wanted!r}, got {actual!r}")
    if isinstance(actual, LowerBound):
        print(f"{name}: at least {len(actual.misses)} (incomplete)")
    else:
        print(f"{name}: {'unknown' if actual is None else len(actual)}")


if __name__ == "__main__":
    main()
