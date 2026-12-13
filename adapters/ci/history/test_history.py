import json
from datetime import timedelta
from pathlib import Path
import unittest

from history import FixtureReader, instant


HERE = Path(__file__).resolve().parent
API = HERE.parents[2] / "api/history"
ROOT = "/repos/r/actions/runs?page=1"


class History(unittest.TestCase):
    def setUp(self):
        self.fixture = json.loads((HERE / "recording.json").read_text())
        self.contract = json.loads((API / "transcript.json").read_text())
        self.request = self.contract["request"]
        self.clock = instant(self.contract["clock_origin"])
        self.reader = None

    def read(self, cursor=None, **change):
        if self.reader is None:
            self.reader = FixtureReader(self.fixture, lambda: self.clock)
        return self.reader.ListJobAttempts(dict(self.request, cursor=cursor) | change)

    def test_contract(self):
        rows = []
        cursor = None
        for _ in range(10):
            p = self.read(cursor)
            if p["state"] == "throttled":
                self.assertEqual(p["cursor"], cursor)
                self.assertEqual(self.read(cursor), p)
                self.clock = instant(p["resume_at_utc"])
                continue
            self.assertEqual(self.read(cursor), p)
            rows.extend(p["records"])
            if p["state"] == "complete":
                break
            self.assertEqual(p["state"], "more")
            cursor = p["cursor"]
            if rows:
                self.clock = instant(self.contract["clock_origin"]) + timedelta(seconds=1)
        self.assertEqual(p["state"], "complete")
        expected = [row for c in self.contract["calls"] for row in c["result"]["records"]]
        for row in expected:
            row["run_attempt_id"] = {"first": "1", "second": "2"}[row["run_attempt_id"]]
        self.assertCountEqual(rows, expected)

    def test_gap_cap_retention(self):
        gap = json.loads((API / "created-window-gap.json").read_text())
        for flags in [dict(repository_wide=False), dict(filtered=True), dict(retention_known=False)]:
            self.reader = None
            self.fixture.update(repository_wide=True, filtered=False, retention_known=True)
            self.fixture.update(flags)
            self.fixture["GET"][ROOT] = [dict(status=200, next_page=None,
                body=dict(workflow_runs=[], total_count=1000))]
            self.assertEqual(self.read(), gap["expected"])

    def test_cursor(self):
        cursor = self.read()["cursor"]
        for kwargs in [dict(cursor="bogus"), dict(cursor=cursor, repo_id="elsewhere"),
                       dict(cursor=cursor, from_utc="2026-11-02T00:00:00Z")]:
            self.assertEqual(self.read(**kwargs)["reason"], "invalid_cursor")
        self.clock += timedelta(minutes=15)
        self.assertEqual(self.read(cursor)["reason"], "invalid_cursor")

    def test_denied_transient_cycle_and_budget(self):
        for sequence, reasons in [
            ([dict(status=403)], ["denied", "denied"]),
            ([dict(status=503)], ["transient", "transient", "budget"]),
            ([dict(status=429, headers={"Retry-After":"901"})], ["budget"]),
        ]:
            self.reader = None
            self.fixture["GET"][ROOT] = sequence
            self.assertEqual([self.read()["reason"] for _ in reasons], reasons)
        self.reader = None
        self.fixture["GET"][ROOT] = [dict(status=200, next_page="1", body=dict(workflow_runs=[]))]
        self.assertEqual(self.read(self.read()["cursor"])["reason"], "unstable_listing")

    def final_jobs(self):
        key = "/repos/r/actions/runs/old/attempts/2/jobs?page=1"
        return self.fixture["GET"][key][0]["body"]["jobs"]

    def terminal(self):
        cursor = None
        for _ in range(10):
            result = self.read(cursor)
            if result["state"] == "throttled":
                self.clock = instant(result["resume_at_utc"])
            elif result["state"] != "more":
                self.assertIsNone(result["cursor"])
                self.assertEqual(self.read(cursor), result)
                return result
            cursor = result["cursor"]
        self.fail("fixture traversal did not terminate")

    def test_malformed_observation_preserves_neighbors(self):
        jobs = self.final_jobs()
        valid = dict(jobs[0], labels=["synthetic-extra"])
        expected = dict(self.contract["calls"][-1]["result"]["records"][1],
                        run_attempt_id="2")
        for malformed in (None, dict(valid, id=[]), dict(valid, status={}),
                          {k: v for k, v in valid.items() if k != "id"}):
            with self.subTest(malformed=malformed):
                self.reader = None
                jobs[:] = [valid, malformed, dict(valid, id="after")]
                result = self.terminal()
                self.assertEqual((result["state"], result["reason"]), ("partial", "truncated"))
                self.assertEqual(result["records"], [expected, dict(expected, job_id="after")])

    def test_missing_next_page_preserves_bound_records(self):
        key = "/repos/r/actions/runs/old/attempts/2/jobs?page=1"
        response = self.fixture["GET"][key][0]
        jobs = response["body"]["jobs"]
        jobs.append(dict(jobs[0], id="second"))
        row = dict(self.contract["calls"][-1]["result"]["records"][1], run_attempt_id="2")
        expected = [row, dict(row, job_id="second")]
        for present in (True, False):
            with self.subTest(next_page_present=present):
                self.reader = None
                if present:
                    self.assertIsNone(response["next_page"])
                else:
                    del response["next_page"]
                result = self.terminal()
                self.assertEqual(result["records"], expected)
                self.assertEqual((result["state"], result["reason"]),
                                 ("complete", None) if present else ("partial", "truncated"))
                foreign = self.read(repo_id="another-repo")
                self.assertEqual((foreign["reason"], foreign["records"]), ("invalid_cursor", []))

    def test_job_page_limit(self):
        jobs = self.final_jobs()
        jobs[:] = [dict(jobs[0], id=str(i)) for i in range(101)]
        result = self.terminal()
        self.assertEqual((result["state"], result["reason"]), ("partial", "truncated"))
        self.assertEqual([row["job_id"] for row in result["records"]],
                         [str(i) for i in range(100)])

    def test_traversal_call_limit(self):
        first = self.read()
        for _ in range(999):
            self.assertEqual(self.read(), first)
        exhausted = self.read(first["cursor"])
        self.assertEqual((exhausted["state"], exhausted["reason"]), ("partial", "budget"))
        self.assertIsNone(exhausted["cursor"])

    def test_missing_nested_page(self):
        del self.fixture["GET"]["/repos/r/actions/runs/old/attempts/2/jobs?page=1"]
        cursor = None
        while True:
            p = self.read(cursor)
            if p["state"] == "throttled":
                self.clock = instant(p["resume_at_utc"])
            elif p["state"] != "more":
                break
            cursor = p["cursor"]
        self.assertEqual((p["state"], p["reason"]), ("partial", "truncated"))


if __name__ == "__main__":
    unittest.main()
