"""Check the team-owned launch example with the Python standard library."""
import csv
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent
START = "2026-12-01T00:00:00Z"
END = "2026-12-15T00:00:00Z"
REPO = "shadow-fixtures/launch-summary"
RUNNER = "pytest"


def summarize(decisions, reports, cutoff):
    compared = set()
    misses = {}
    for report in reports:
        key = (report["decision"], report["pr"], report["head"])
        if key not in decisions:
            continue
        decision, pr, head = key
        for receipt in report["received"]:
            if receipt > cutoff:
                continue
            compared.add(pr)
            for test, attempt, outcome, classification in report["results"]:
                if outcome in ("failed", "errored") and test != decisions[key]:
                    identity = (decision, REPO, head, RUNNER, report["run"],
                                report["run_attempt"], test, attempt)
                    misses[identity] = classification
    return compared, misses


def main():
    with (ROOT / "decisions.csv").open() as source:
        decisions = {(row["decision"], row["pr"], row["head"]): row["selected"]
                     for row in csv.DictReader(source) if START <= row["decided_at"] < END}
    reports = json.loads((ROOT / "reports.json").read_text())
    flaky = {("d1", REPO, "1" * 40, RUNNER, "r1", "1", "retry", n): "flaky" for n in (1, 2)}
    late = ("d2", REPO, "2" * 40, RUNNER, "r2", "1", "ledger", 1)
    for cutoff, prs, misses in [
        (END, {"101"}, flaky),
        ("2026-12-15T12:00:00Z", {"101", "102"}, flaky | {late: "unknown"}),
    ]:
        actual = summarize(decisions, reports, cutoff)
        if actual != (prs, misses):
            raise SystemExit(f"{cutoff}: expected {(prs, misses)!r}, got {actual!r}")
        print(f"{cutoff}: compared PRs={len(prs)}, miss occurrences={len(misses)}")


if __name__ == "__main__":
    main()
