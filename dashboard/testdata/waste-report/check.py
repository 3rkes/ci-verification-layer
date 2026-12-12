"""Recompute display expectations from the synthetic change records."""
import json
from pathlib import Path


def estimate(changes, metric):
    total = sum(c[metric] for c in changes)
    priced = [c for c in changes if c["rate_cents"] is not None]
    covered = sum(c[metric] for c in priced)
    cents = sum(c[metric] * c["rate_cents"] for c in priced)
    amount = f"${cents // 100}.{cents % 100:02}"
    if covered == total:
        return amount
    if covered == 0:
        return "Unknown"
    return f"{amount} partial ({covered}/{total} min priced)"


def report(changes):
    if changes is None:
        return dict.fromkeys(
            ("measured_ci", "estimated_cost", "unrelated_tests", "agent_share",
             "flaky_time", "estimated_savings"), "Unknown"
        ) | {"flaky_tests": None}

    count = len(changes)
    agents = sum(c["author"] == "agent" for c in changes)
    retries = [c["flaky_retries"] for c in changes]
    return {
        "measured_ci": f"{sum(c['ci_minutes'] for c in changes)} min",
        "estimated_cost": estimate(changes, "ci_minutes"),
        "unrelated_tests": f"{sum(c['unrelated_minutes'] for c in changes)} min",
        "agent_share": f"{agents}/{count} ({agents / count:.0%})" if count else "N/A (no changes)",
        "flaky_time": f"{sum(sum(r.values()) for r in retries)} min",
        "flaky_tests": sorted({name for retry in retries for name in retry}),
        "estimated_savings": estimate(changes, "unrelated_minutes"),
    }


cases = json.loads(Path(__file__).with_name("cases.json").read_text())
for name, case in cases.items():
    actual = report(case["changes"])
    if actual != case["expected"]:
        raise SystemExit(f"{name}: expected {case['expected']!r}, got {actual!r}")
    print(f"PASS {name}")
