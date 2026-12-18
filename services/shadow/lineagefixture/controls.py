"""Offline oracle for the repository-owned, single-test lineage controls."""

from dataclasses import dataclass, replace
from typing import NamedTuple, Optional, Union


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


def valid_test_name(value):
    return type(value) is str and bool(value.strip())


def valid_scope(scope):
    return (isinstance(scope, Scope) and positive_identity(scope.run_attempt)
            and all(type(value) is str and value.strip()
                    for value in (scope.repo, scope.decision, scope.head, scope.run)))


@dataclass
class LowerBound:
    misses: set


def compare(expected, selected, rows, complete) -> Optional[set]:
    """Only a complete comparison can certify an exact set of misses."""
    if complete is not True:
        return None
    result = compare_evidence(expected, selected, rows, complete)
    return result if isinstance(result, set) else None


def compare_evidence(expected, selected, rows, complete) -> Union[set, LowerBound, None]:
    """Return an exact set, a nonempty lower bound, or None if unknown."""
    if rows is None or type(selected) not in (set, frozenset, list, tuple):
        return None
    if any(not valid_test_name(test) for test in selected):
        return None
    if not valid_scope(expected):
        return None
    executions = {}
    conflicts = set()
    for row in rows:
        if (not isinstance(row, Row) or not valid_scope(row.scope) or row.scope != expected
                or not valid_test_name(row.test)
                or not positive_identity(row.retry) or row.outcome not in ("passed", "failed")):
            complete = False
            continue
        key = (row.scope, row.test, row.retry)
        if executions.setdefault(key, row.outcome) != row.outcome:
            complete = False
            conflicts.add(key)
    misses = {key for key, result in executions.items()
              if result == "failed" and key not in conflicts and key[1] not in selected}
    if complete is True:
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
        check(name, compare_evidence(scope, set(), rows, True), wanted)
        if isinstance(wanted, set):
            check(f"projection {name}", compare(scope, set(), rows, True), wanted)
            for complete in ("false", 1, None, False):
                label = f"{name} complete={complete!r}"
                check(f"projection {label}", compare(scope, set(), rows, complete), None)
                check(label, compare_evidence(scope, set(), rows, complete),
                      LowerBound(wanted) if wanted else None)
    check("incomplete report", compare_evidence(scope, set(), [first], False), LowerBound({one}))
    check("incomplete empty report", compare_evidence(scope, set(), [], False), None)
    opaque = replace(first, test=" suite/test ")
    check("opaque omitted failure", compare_evidence(scope, {first.test}, [first, opaque, None], True),
          LowerBound({(scope, opaque.test, 1)}))
    check("missing selection", compare_evidence(scope, None, [first], True), None)
    check("selected failure", compare_evidence(scope, {first.test}, [first], True), set())

    longer = first.test + "-long"
    failures = [first, retry, first, retry]
    inventories = [
        ("scalar exact", first.test, True, None),
        ("scalar substring", longer, True, None),
        ("noncollection", 42, True, None),
        ("mixed nonstring", {first.test, 1}, True, None),
        ("mixed empty", [longer, ""], True, None),
        ("mixed incomplete", [longer, None], False, None),
        ("longer ID", {longer}, True, {one, two}),
        ("exact ID", {first.test}, True, set()),
        ("longer ID incomplete", {longer}, False, LowerBound({one, two})),
    ]
    for name, selected, complete, wanted in inventories:
        check(name, compare_evidence(scope, selected, failures, complete), wanted)
        check(f"projection {name}", compare(scope, selected, failures, complete),
              wanted if complete else None)

    check("projection missing report", compare(scope, set(), None, True), None)
    check("projection verified empty", compare(scope, set(), [], True), set())
    check("projection incomplete", compare(scope, set(), [first], False), None)
    check("projection malformed first", compare(scope, set(), [None, first], True), None)
    check("projection malformed last", compare(scope, set(), [first, None], True), None)
    check("projection exact retries", compare(scope, set(), [first, retry], True), {one, two})

    class StrSubclass(str):
        pass

    class UnhashableStr(str):
        __hash__ = None

    for value in ("", " \t", None, StrSubclass(first.test), UnhashableStr(first.test)):
        label = f"{type(value).__name__} {value!r}"
        check(f"invalid selection {label}", compare_evidence(scope, [longer, value], failures, True), None)
        malformed = replace(first, test=value, outcome="passed")
        check(f"invalid test alone {label}", compare_evidence(scope, set(), [malformed], True), None)
        for order, rows in (("first", [malformed, first, retry]),
                            ("last", [first, retry, malformed])):
            check(f"invalid test names preserve independent failed retries {label} {order}",
                  compare_evidence(scope, set(), rows, True), LowerBound({one, two}))
            check(f"projection invalid test {label} {order}", compare(scope, set(), rows, True), None)

    check("opaque selection matches only literal ID",
          compare_evidence(scope, {opaque.test}, [first, opaque], True), {one})
    check("opaque failure retains padding",
          compare_evidence(scope, {first.test}, [opaque], True), {(scope, opaque.test, 1)})

    for field in ("repo", "decision", "head", "run"):
        literal = getattr(scope, field)
        padded = scope._replace(**{field: f" {literal} "})
        padded_row = replace(first, scope=padded)
        check(f"literal {field} mismatch", compare_evidence(scope, set(), [padded_row], True), None)
        check(f"literal {field} match", compare_evidence(padded, set(), [padded_row], True),
              {(padded, first.test, 1)})
        for value in ("", " \t", None, 1, [literal], StrSubclass(literal)):
            label = f"{field} {type(value).__name__} {value!r}"
            invalid = scope._replace(**{field: value})
            malformed = replace(first, scope=invalid, outcome="passed")
            check(f"matching incomplete scope cannot certify lineage {label}",
                  compare_evidence(invalid, set(), [malformed], True), None)
            check(f"invalid expected {label} empty", compare_evidence(invalid, set(), [], True), None)
            check(f"invalid row {label} alone", compare_evidence(scope, set(), [malformed], True), None)
            for order, rows in (("first", [malformed, first, retry]),
                                ("last", [first, retry, malformed])):
                check(f"invalid row {label} {order}", compare_evidence(scope, set(), rows, True),
                      LowerBound({one, two}))

    class IntSubclass(int):
        pass

    for value in (True, False, 1.0, 1.5, "1", None, 0, -1, IntSubclass(1)):
        label = f"{type(value).__name__} {value!r}"
        bad_scope = scope._replace(run_attempt=value)
        bad_attempt = replace(first, scope=bad_scope)
        check(f"expected attempt {label}", compare_evidence(bad_scope, set(), [], True), None)
        check(f"matching invalid attempts {label}",
              compare_evidence(bad_scope, set(), [bad_attempt], True), None)
        for field, malformed in (("attempt", bad_attempt), ("retry", replace(first, retry=value))):
            for order, rows in (("alone", [malformed]), ("first", [malformed, first]),
                                ("last", [first, malformed])):
                wanted = None if order == "alone" else LowerBound({one})
                check(f"invalid {field} {label} {order}", compare_evidence(scope, set(), rows, True), wanted)


def check(name, actual, wanted):
    if actual != wanted:
        raise AssertionError(f"{name}: expected {wanted!r}, got {actual!r}")
    if isinstance(actual, LowerBound):
        print(f"{name}: at least {len(actual.misses)} (incomplete)")
    else:
        print(f"{name}: {'unknown' if actual is None else len(actual)}")


if __name__ == "__main__":
    main()
