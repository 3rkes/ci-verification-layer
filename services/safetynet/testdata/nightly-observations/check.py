"""Replay the synthetic fixture using elapsed minutes and the Python standard library."""
import json
from pathlib import Path


def observe(case, minute, config):
    deadline = config["timeout_minutes"]
    seen_partial = False
    selected = set(config["selected"])
    for arrival, results in case["events"]:
        if arrival > minute:
            break
        if set(results) != set(config["suite"]):
            seen_partial = True
            continue
        failures = {test for test, outcome in results.items() if outcome == "fail"}
        late = arrival > deadline
        return ["complete-late" if late else "complete", deadline if late else None,
                len(failures & selected), len(failures - selected)]

    due = minute >= deadline
    state = "incomplete" if seen_partial else ("missing" if due else "pending")
    return [state, deadline if due else None, None, None]


def main():
    config = json.loads(Path(__file__).with_name("timelines.json").read_text())
    for case in config["cases"]:
        for _, results in case["events"]:
            if not set(results) <= set(config["suite"]) or not set(results.values()) <= {"pass", "fail"}:
                raise ValueError(f"Invalid synthetic results in {case['name']}")
        for minute, *expected in case["checks"]:
            actual = observe(case, minute, config)
            if actual != expected:
                raise SystemExit(f"{case['name']} at +{minute}: expected {expected}, got {actual}")
        print(f"{case['name']}: {len(case['checks'])} checkpoints passed")


if __name__ == "__main__":
    main()
