"""Offline classification of synthetic pytest phase reports."""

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
    return Result(getattr(report, "outcome", ""), hasattr(report, "wasxfail"))


def tally(reports, native_exit):
    counts = Counter()
    unresolved_phases = Counter()
    for report in reports:
        phase = getattr(report, "when", None)
        if phase == "call":
            counts[classify(report).category] += 1
        elif phase in ("setup", "teardown"):
            if getattr(report, "outcome", None) != "passed":
                unresolved_phases[phase] += 1
        else:
            unresolved_phases["unknown"] += 1

    summary = {"native_exit": native_exit, "counts": dict(counts)}
    if unresolved_phases:
        summary["unresolved_phases"] = dict(unresolved_phases)
    return summary
