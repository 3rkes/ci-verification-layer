"""Reduce synthetic subreports for one inventory item without running pytest."""

from dataclasses import dataclass
from typing import Literal

Verdict = Literal["passed", "failed", "skipped"]


@dataclass(frozen=True)
class Observation:
    exit_code: int
    parent: Verdict | None
    failed_children: tuple[str, ...]
    skipped_children: tuple[str, ...]
    affected_items: tuple[str, ...]
    requires_full_suite: bool
    selection_misses: None = None  # No selection comparison is supplied.


def observe(exit_code: int, parent: Verdict | None, children: list[Verdict]) -> Observation:
    """Aliases identify positions within this single synthetic parent."""
    failed = []
    skipped = []
    for index, verdict in enumerate(children, start=1):
        if verdict == "failed":
            failed.append(f"child-{index}")
        elif verdict == "skipped":
            skipped.append(f"child-{index}")
        elif verdict != "passed":
            raise ValueError("invalid child verdict")

    if parent not in (None, "passed", "failed", "skipped"):
        raise ValueError("invalid parent verdict")
    return Observation(
        exit_code=exit_code,
        parent=parent,
        failed_children=tuple(failed),
        skipped_children=tuple(skipped),
        affected_items=("item-1",) if failed or parent == "failed" else (),
        requires_full_suite=parent is None,
    )
