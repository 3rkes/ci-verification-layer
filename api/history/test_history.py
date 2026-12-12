"""Acceptance examples for the proposed v1 seam. Uses a synthetic clock."""
import json
import unittest
from datetime import datetime, timedelta
from pathlib import Path


def instant(value):
    return datetime.fromisoformat(value.replace("Z", "+00:00"))


class HistoryContract(unittest.TestCase):
    def setUp(self):
        self.fixture = json.loads(Path(__file__).with_name("transcript.json").read_text())
        self.query = self.fixture["request"]

    def test_replay_after_throttle_and_count_distinct_attempts(self):
        cursor = self.query["cursor"]
        clock = instant(self.fixture["clock_origin"])
        earliest = clock
        jobs = {}
        start = instant(self.query["from_utc"])
        end = instant(self.query["to_utc"])
        self.assertLess(instant(self.fixture["run_created_at"]), start)
        states = []
        for call in self.fixture["calls"]:
            self.assertEqual(call["input_cursor"], cursor)
            self.assertGreaterEqual(clock + timedelta(seconds=call["at"]), earliest)
            page = call["result"]
            states.append(page["state"])
            self.assertLessEqual(len(page["records"]), 100)
            if page["state"] == "throttled":
                self.assertEqual(page["records"], [])
                self.assertEqual(page["cursor"], cursor)
                earliest = instant(page["resume_at_utc"])
            cursor = page["cursor"]
            for row in page["records"]:
                self.assertEqual(row["repo_id"], self.query["repo_id"])
                self.assertTrue(start <= instant(row["started_at"]) < end)
                key = tuple(row[field] for field in
                            ("repo_id", "run_id", "run_attempt_id", "job_id"))
                self.assertEqual(jobs.setdefault(key, row), row)
        self.assertEqual(states, ["more", "throttled", "complete"])
        self.assertIsNone(cursor)
        durations = []
        for row in jobs.values():
            if row["ended_at"] is not None:
                seconds = (instant(row["ended_at"]) - instant(row["started_at"])).total_seconds()
                if seconds >= 0:
                    durations.append(int(seconds))
        self.assertEqual(sorted(durations), [2, 61])
        self.assertEqual(len(jobs) - len(durations), 2)
        modeled_minutes = sum((seconds + 59) // 60 for seconds in durations)
        self.assertEqual(modeled_minutes * 8000, 24000)  # synthetic USD micros, model v1

    def test_empty_created_window_can_hide_an_in_window_retry(self):
        case = json.loads(Path(__file__).with_name("created-window-gap.json").read_text())
        start, end = instant(case["from_utc"]), instant(case["to_utc"])
        parent = case["synthetic_parent"]
        self.assertGreater(parent["attempt"], 1)
        self.assertLess(instant(parent["created_at"]), start)
        self.assertTrue(start <= instant(parent["job_started_at"]) < end)
        self.assertEqual(case["created_window_listing"], {"runs": [], "next_page": None})
        self.assertEqual(case["expected"], {
            "records": [], "state": "partial", "reason": "truncated",
            "cursor": None, "resume_at_utc": None,
        })

    def test_incomplete_endings_preserve_first_page(self):
        first = self.fixture["calls"][0]["result"]
        for ending in self.fixture["alternative_endings"]:
            with self.subTest(reason=ending["reason"]):
                self.assertIsNone(ending["cursor"])
                self.assertIn(ending["state"], {"partial", "unavailable"})
                self.assertTrue(ending["reason"])
                self.assertEqual(len(first["records"] + ending["records"]), 1)


if __name__ == "__main__":
    unittest.main()
