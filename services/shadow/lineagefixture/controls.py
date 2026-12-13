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


def compare(expected, selected, rows, complete):
    """Return exact missed execution IDs, or None for outstanding evidence."""
    if not complete or selected is None or rows is None:
        return None
    executions = {}
    for row in rows:
        if row.scope != expected or not row.test or row.retry < 1:
            return None
        key = (row.scope, row.test, row.retry)
        if row.outcome not in ("passed", "failed"):
            return None
        if executions.setdefault(key, row.outcome) != row.outcome:
            return None
    return {key for key, result in executions.items()
            if result == "failed" and key[1] not in selected}


def main():
    scope = Scope("fixture/repo", "decision-1", "a" * 40, "full-7", 1)
    first = Row(scope, "suite/test", 1, "failed")
    retry = replace(first, retry=2)
    one = (scope, first.test, 1)
    two = (scope, first.test, 2)
    controls = [
        ("stale head", [replace(first, scope=scope._replace(head="b" * 40))], None),
        ("wrong run", [first, replace(first, scope=scope._replace(run="full-8"))], None),
        ("wrong run attempt", [replace(first, scope=scope._replace(run_attempt=2))], None),
        ("wrong repository", [replace(first, scope=scope._replace(repo="fixture/other"))], None),
        ("wrong decision", [replace(first, scope=scope._replace(decision="decision-2"))], None),
        ("repeat delivery", [first, first], {one}),
        ("distinct failed retry", [first, retry, retry], {one, two}),
        ("conflicting repeat", [first, replace(first, outcome="passed")], None),
        ("missing report", None, None),
        ("complete pass", [replace(first, outcome="passed")], set()),
    ]
    for name, rows, wanted in controls:
        check(name, compare(scope, set(), rows, True), wanted)
    check("incomplete report", compare(scope, set(), [first], False), None)
    check("missing selection", compare(scope, None, [first], True), None)
    check("selected failure", compare(scope, {first.test}, [first], True), set())


def check(name, actual, wanted):
    if actual != wanted:
        raise AssertionError(f"{name}: expected {wanted!r}, got {actual!r}")
    print(f"{name}: {'unknown' if actual is None else len(actual)}")


if __name__ == "__main__":
    main()
