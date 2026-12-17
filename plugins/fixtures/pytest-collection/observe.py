"""Local observations of synthetic report dictionaries only."""

COLLECTORS = ("c01", "c02")
CASES = ("t01", "t02")
OUTCOMES = ("passed", "skipped", "failed")


def observe(reports, native_status):
    """Keep collector and case evidence separate, even after collection errors."""
    collectors = {}
    cases = {}
    unknown = False

    for report in reports:
        if not isinstance(report, dict):
            unknown = True
            continue
        kind = report.get("kind")
        alias = report.get("alias")
        outcome = report.get("outcome")
        if outcome not in OUTCOMES:
            unknown = True
            continue

        if kind == "CollectReport" and alias in COLLECTORS:
            target = collectors
        elif kind == "TestReport" and alias in CASES:
            phase = report.get("when")
            if phase not in ("setup", "call", "teardown"):
                unknown = True
                continue
            # Successful setup or teardown alone says nothing about the call.
            if phase != "call" and outcome == "passed":
                continue
            target = cases
        else:
            unknown = True
            continue

        previous = target.get(alias)
        if previous is not None and previous != outcome:
            unknown = True
        if previous != "failed":
            target[alias] = outcome

    return {
        "collectors": collectors,
        "cases": cases,
        "unknown_evidence": unknown or not collectors or not cases,
        "native_status": native_status,
        # Reports alone supply neither a full inventory nor a shadow comparison.
        "complete": False if "failed" in collectors.values() else None,
        "misses": None,
    }
