"""Replay launch deliveries through the repository's executable consumer contract."""
import json
import sys
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[3] / "api"))
from test_contracts import IncompleteEvidence, MissComparison, example


def decode_deliveries(raw):
    def unique_keys(pairs):
        event = {}
        for key, value in pairs:
            if key in event:
                raise ValueError(f"duplicate event key: {key}")
            event[key] = value
        return event

    return json.loads(raw, object_pairs_hook=unique_keys)


class LaunchEvents(unittest.TestCase):
    def assert_duplicate_coverage_rejected(self, fields):
        events = decode_deliveries((HERE / "deliveries.json").read_text())
        retry = events[3]
        del retry["coverage"]
        raw_retry = json.dumps(retry)[:-1] + ", " + fields + "}"
        with self.assertRaisesRegex(ValueError, "^duplicate event key: coverage$"):
            decode_deliveries("[" + raw_retry + "]")

    def test_duplicate_coverage_populated_first(self):
        self.assert_duplicate_coverage_rejected('"coverage": ["src/user.py"], "coverage": []')

    def test_duplicate_coverage_empty_first(self):
        self.assert_duplicate_coverage_rejected('"coverage": [], "coverage": ["src/user.py"]')

    def test_duplicate_coverage_escaped(self):
        self.assert_duplicate_coverage_rejected(r'"coverage": ["src/user.py"], "cover\u0061ge": []')

    def test_delivery_sequence(self):
        events = decode_deliveries((HERE / "deliveries.json").read_text())
        original, redelivery, conflict, retry, rerun = events
        self.assertEqual(redelivery, original)
        self.assertNotIn("coverage", original)
        self.assertEqual(retry["coverage"], [])
        self.assertEqual(retry["test_attempt"], original["test_attempt"] + 1)
        self.assertNotEqual(rerun["run_attempt_id"], original["run_attempt_id"])
        self.assertEqual(rerun["test_attempt"], 1)

        decision = example("selection")
        binding = ("decision-7", 17, "b" * 40, "pytest")
        runs = {("example/widgets", "run-11", attempt): binding
                for attempt in ("attempt-1", "attempt-2")}
        comparison = MissComparison(runs)

        def observe(event):
            comparison.observe(decision, 17, event)

        observe(original)
        observe(redelivery)
        self.assertEqual(comparison.count(), 1)
        self.assertEqual(list(comparison.observations.values()), [original])

        with self.assertRaisesRegex(IncompleteEvidence, "conflicting observation"):
            observe(conflict)
        self.assertEqual(list(comparison.observations.values()), [original])
        self.assertEqual(list(comparison.misses.values()), [example("miss-pending")])
        with self.assertRaises(IncompleteEvidence):
            comparison.count()

        observe(retry)
        observe(rerun)
        retained = list(comparison.observations.values())
        self.assertCountEqual(retained, [original, retry, rerun])
        self.assertEqual(len(comparison.misses), 2)
        self.assertEqual(sum(event["duration_ms"] for event in retained), 75)
        measured = [event["coverage"] for event in retained if "coverage" in event]
        self.assertCountEqual(measured, [[], ["src/user.py"]])
        with self.assertRaises(IncompleteEvidence):
            comparison.count()


if __name__ == "__main__":
    unittest.main()
