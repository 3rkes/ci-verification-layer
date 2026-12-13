"""Partition synthetic observations by repository and tested revision."""

from collections import defaultdict
from dataclasses import dataclass
from datetime import datetime


@dataclass(frozen=True)
class Observation:
    repository: str
    revision: str
    run: str
    attempt: int
    outcome: str
    completed: str | None
    published: str | None
    received: str | None


# Half-open UTC windows for this fixture only.
BOUNDARIES = tuple(datetime(2026, month, 1) for month in (1, 2, 3, 4))
WINDOWS = ("training", "calibration", "evaluation")
FORMAT = "%Y-%m-%dT%H:%M:%SZ"


def window(value):
    if not isinstance(value, str):
        return None
    try:
        instant = datetime.strptime(value, FORMAT)
    except ValueError:
        return None
    if instant.strftime(FORMAT) != value:
        return None
    for name, start, end in zip(WINDOWS, BOUNDARIES, BOUNDARIES[1:]):
        if start <= instant < end:
            return name
    return None


def partition(rows):
    """Hold a whole revision unless all its evidence belongs to one window."""
    cohorts = defaultdict(list)
    for row in rows:
        cohorts[row.repository, row.revision].append(row)

    result = {}
    for key, cohort in cohorts.items():
        windows = set()
        for row in cohort:
            dates = (row.completed, row.published, row.received)
            windows.update(window(value) for value in dates)
            # Valid fixed-width UTC strings sort chronologically.
            if None not in windows and dates != tuple(sorted(dates)):
                windows.add(None)
        result[key] = windows.pop() if len(windows) == 1 and None not in windows else "held"
    return result
