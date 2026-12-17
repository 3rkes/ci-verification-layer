"""Plain-text view of one synthetic shadow comparison."""

from dataclasses import dataclass


# Escape every str.splitlines() boundary and keep literal escapes distinct.
_LINE_ESCAPES = str.maketrans({
    "\\": r"\\", "\n": r"\n", "\r": r"\r", "\v": r"\v", "\f": r"\f",
    "\x1c": r"\x1c", "\x1d": r"\x1d", "\x1e": r"\x1e", "\x85": r"\x85",
    "\u2028": r"\u2028", "\u2029": r"\u2029",
})


@dataclass(frozen=True)
class Miss:
    test: str
    attempt: int
    flaky_classification: str = "unknown"


@dataclass(frozen=True)
class JoinedEvidence:
    head: str
    complete: bool
    misses: tuple[Miss, ...] | None
    expected_ids: tuple[str, ...] | None = None
    selected_ids: tuple[str, ...] | None = None


def _identities(ids: tuple[str, ...] | None) -> set[str] | None:
    """Reject malformed inventories without normalizing opaque identities."""
    if not isinstance(ids, tuple):
        return None
    unique = set()
    for test in ids:
        if type(test) is not str or not test.strip() or test in unique:
            return None
        unique.add(test)
    return unique


def render(head: str, evidence: JoinedEvidence | None = None) -> str:
    """Render a joined, delivery-deduplicated comparison for the requested head."""
    if (type(head) is not str or len(head) not in (40, 64)
            or any(c not in "0123456789abcdef" for c in head)):
        raise ValueError("expected a full lowercase commit SHA")

    lines = [f"Shadow summary for {head}"]
    if evidence is None or type(evidence.head) is not str or evidence.head != head:
        lines.append("Evidence missing. Total misses unknown.")
        return "\n".join(lines)

    expected = _identities(evidence.expected_ids)
    selected = _identities(evidence.selected_ids)
    omitted = None
    if expected is not None and selected is not None and selected <= expected:
        omitted = expected - selected
        lines.append(f"Would run {len(selected)} of {len(expected)} tests.")

    if evidence.misses is None:
        lines.append("Evidence missing. Total misses unknown.")
    else:
        valid = []
        for miss in evidence.misses:
            attempt = getattr(miss, "attempt", None)
            if type(attempt) is int and attempt > 0:
                valid.append(miss)
        invalid = len(evidence.misses) - len(valid)
        count = len(valid)
        conflicts = 0
        if omitted is not None:
            conflicts = sum(miss.test not in omitted for miss in valid)
            count -= conflicts
        unit = "miss" if count == 1 else "misses"
        if conflicts:
            rows = "1 row conflicts" if conflicts == 1 else f"{conflicts} rows conflict"
            lines.append(f"Evidence incomplete. At least {count} known {unit}. "
                         f"{rows} with the proposal.")
        elif evidence.complete is True and not invalid:
            lines.append(f"Verified: {count} {unit}.")
        elif count:
            lines.append(f"Evidence incomplete. At least {count} known {unit}.")
        else:
            lines.append("Evidence incomplete. Total misses unknown.")
        if invalid:
            lines.append("1 row with an invalid attempt." if invalid == 1
                         else f"{invalid} rows with invalid attempts.")
        for miss in valid:
            label = " (retry)" if miss.attempt > 1 else ""
            test = miss.test.translate(_LINE_ESCAPES)
            classification = miss.flaky_classification.translate(_LINE_ESCAPES)
            lines.append(f"- {test}, attempt {miss.attempt}{label}, "
                         f"classification: {classification}")
    return "\n".join(lines)
