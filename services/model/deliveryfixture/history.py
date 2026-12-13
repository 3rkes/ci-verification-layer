"""In-memory reference fixture for one synthetic run and test."""

from enum import Enum


class Outcome(Enum):
    PASS = "pass"
    FAIL = "fail"
    UNKNOWN = "unknown"


class History:
    """Attempt numbers identify executions within this fixture's single run/test."""

    def __init__(self):
        self._observations = {}

    def evidence(self, attempt):
        return tuple(self._observations.get(attempt, ()))

    def outcome(self, attempt):
        evidence = self.evidence(attempt)
        return evidence[0] if len(evidence) == 1 else Outcome.UNKNOWN

    def deliver(self, attempt, outcome):
        if type(attempt) is not int or attempt < 1 or type(outcome) is not Outcome:
            raise ValueError("expected a positive attempt and normalized outcome")
        if attempt not in self._observations:
            self._observations[attempt] = [outcome]
            return "first" if attempt == 1 else "retry"
        evidence = self._observations[attempt]
        if outcome in evidence:
            return "duplicate"
        evidence.append(outcome)
        return "conflict"
