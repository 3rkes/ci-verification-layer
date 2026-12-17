"""Plain-text view of one synthetic shadow comparison."""

from dataclasses import dataclass


# Escape every str.splitlines() boundary and keep literal escapes distinct.
_TEST_ID_ESCAPES = str.maketrans({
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


def render(head: str, evidence: JoinedEvidence | None = None) -> str:
    """Render a joined, delivery-deduplicated comparison for the requested head."""
    if len(head) not in (40, 64) or any(c not in "0123456789abcdef" for c in head):
        raise ValueError("expected a full lowercase commit SHA")

    lines = [f"Shadow summary for {head}"]
    if evidence is None or evidence.head != head or evidence.misses is None:
        lines.append("Evidence missing. Total misses unknown.")
    else:
        count = len(evidence.misses)
        unit = "miss" if count == 1 else "misses"
        if evidence.complete is True:
            lines.append(f"Verified: {count} {unit}.")
        elif count:
            lines.append(f"Evidence incomplete. At least {count} known {unit}.")
        else:
            lines.append("Evidence incomplete. Total misses unknown.")
        for miss in evidence.misses:
            label = " (retry)" if miss.attempt > 1 else ""
            test = miss.test.translate(_TEST_ID_ESCAPES)
            lines.append(f"- {test}, attempt {miss.attempt}{label}, "
                         f"classification: {miss.flaky_classification}")
    return "\n".join(lines)
