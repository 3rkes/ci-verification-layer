"""Offline classification of synthetic pytest call reports."""

from collections import Counter
from dataclasses import dataclass


@dataclass(frozen=True)
class Result:
    outcome: str
    has_wasxfail: bool

    @property
    def category(self):
        if self.outcome == "skipped":
            return "xfail" if self.has_wasxfail else "skipped"
        if self.outcome == "passed":
            return "xpass" if self.has_wasxfail else "passed"
        # A strict XPASS can be indistinguishable from any other failure.
        if self.outcome == "failed":
            return "failed"
        return "unresolved"


def classify(report):
    return Result(report.outcome, hasattr(report, "wasxfail"))


def tally(reports, native_exit):
    counts = Counter(classify(report).category for report in reports)
    return {"native_exit": native_exit, "counts": dict(counts)}
