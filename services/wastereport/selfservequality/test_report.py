import json
import unittest

from report import HISTORY, reports, summarize


class QualityTest(unittest.TestCase):
    def test_transcript(self):
        result = reports()["sources"]["api/history/transcript.json"]
        self.assertEqual(result["window_run_attempts_with_job_starts"], 2)
        self.assertEqual(result["window_job_attempts"], 4)
        self.assertEqual(result["observed_jobs_with_unknown_duration"], 2)
        self.assertEqual(result["observed_run_attempts_missing_test_evidence"], 2)
        self.assertEqual(result["observed_run_attempts_with_uncertain_agent_attribution"], 2)

    def test_partial_empty_and_exhaustive_empty(self):
        gap = reports()["sources"]["api/history/created-window-gap.json"]
        self.assertEqual(gap["observed_job_attempts"], 0)
        self.assertIsNone(gap["window_job_attempts"])
        self.assertIsNone(gap["window_run_attempts_with_job_starts"])
        self.assertEqual(gap["history_reason"], "truncated")
        source = json.loads((HISTORY / "transcript.json").read_text())
        page = dict(source["calls"][-1]["result"], records=[])
        self.assertEqual(summarize(source["request"], [page])["window_job_attempts"], 0)

    def test_measured_zero(self):
        source = json.loads((HISTORY / "transcript.json").read_text())
        page = source["calls"][-1]["result"]
        row = page["records"][0]
        page["records"] = [dict(row, ended_at=row["started_at"])]
        self.assertEqual(summarize(source["request"], [page])["observed_jobs_with_unknown_duration"], 0)
