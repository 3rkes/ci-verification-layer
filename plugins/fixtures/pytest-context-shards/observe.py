"""Reconcile synthetic pytest context hits without collecting live coverage."""

from collections import Counter
from dataclasses import dataclass


@dataclass(frozen=True)
class Measurement:
    confirmed: frozenset[tuple[str, int]]
    complete: bool


def reconcile(expected, arrivals):
    """Each expected shard must report exactly once, even if it has no hits."""
    required = Counter(expected)
    received = Counter()
    confirmed = set()
    for shard, hits in arrivals:
        received[shard] += 1
        if shard in required:
            confirmed.update(hits)

    complete = bool(required) and received == required and all(
        count == 1 for count in required.values()
    )
    return Measurement(frozenset(confirmed), complete)
