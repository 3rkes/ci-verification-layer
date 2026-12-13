"""Offline comparison for a fixed synthetic decision. Customer execution stays in CI."""
import json
import os
import re
import subprocess
import time

INVENTORY = {"fixture/selected", "fixture/omitted"}
SELECTED = {"fixture/selected"}


def unique_fields(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            return None  # Reject this object while retaining other deliveries.
        result[key] = value
    return result


def compare():
    deadline = time.monotonic() + 3
    summary = {"full_suite": True, "comparison_complete": False, "observed_misses": 0}
    seen = {}
    misses = set()
    try:
        head = os.environ["FIXTURE_HEAD"]
        if not re.fullmatch(r"(?:[0-9a-f]{40}|[0-9a-f]{64})", head):
            return summary
        actual = subprocess.check_output(
            ["git", "rev-parse", "--verify", "HEAD^{commit}"],
            cwd=os.environ["GITHUB_WORKSPACE"], timeout=deadline-time.monotonic(),
            stderr=subprocess.DEVNULL, text=True,
        ).strip()
        decision = os.environ["DECISION_ID"]
        run = os.environ["RUN_ID"]
        attempt_id = os.environ["RUN_ATTEMPT"]
        if (actual != head or actual != os.environ["EXPECTED_PR_HEAD"]
                or actual != os.environ["ATTEMPT_HEAD"] or not decision or not run or not attempt_id):
            return summary
        raw = os.environ.get("FIXTURE_REPORTS", "")
        if len(raw) > 65536:
            return summary
        reports = json.loads(raw, object_pairs_hook=unique_fields)
        if not isinstance(reports, list):
            return summary
        complete = True
        terminal = False
        executed = set()
        for report in reports:
            if time.monotonic() >= deadline:
                return summary
            if (not isinstance(report, dict) or set(report) != {"head", "decision", "run", "attempt", "terminal_full", "events"}
                    or (report["head"], report["decision"], report["run"], report["attempt"])
                    != (actual, decision, run, attempt_id)
                    or type(report["terminal_full"]) is not bool or not isinstance(report["events"], list)):
                complete = False
                continue
            terminal |= report["terminal_full"]
            for event in report["events"]:
                if not isinstance(event, list) or len(event) != 3:
                    complete = False
                    continue
                test, attempt, outcome = event
                if (not isinstance(test, str) or test not in INVENTORY or type(attempt) is not int
                        or attempt < 1 or outcome not in ("passed", "failed", "error", "skipped")):
                    complete = False
                    continue
                identity = (test, attempt)
                if seen.setdefault(identity, outcome) != outcome:
                    complete = False
                    continue
                if outcome != "skipped":
                    executed.add(test)
                if test not in SELECTED and outcome in ("failed", "error"):
                    misses.add(identity)
                    summary["observed_misses"] = len(misses)
        summary["comparison_complete"] = (time.monotonic() < deadline and complete and terminal
                                           and executed == INVENTORY)
    except (OSError, ValueError, KeyError, RecursionError, subprocess.SubprocessError):
        pass
    return summary


if __name__ == "__main__":
    result = json.dumps(compare(), separators=(",", ":"))
    print(result)
    if "GITHUB_OUTPUT" in os.environ:
        with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
            print("comparison=" + result, file=output)
