import json
import unittest
from pathlib import Path

HERE = Path(__file__).parent


def unique_fields(pairs):
    fields = {}
    for key, value in pairs:
        if key in fields:
            raise ValueError("duplicate report field")
        fields[key] = value
    return fields


class MinimalExport(unittest.TestCase):
    def setUp(self):
        self.text = (HERE / "report.txt").read_text()
        self.json = (HERE / "report.json").read_text()

    def audit_json(self, raw):
        report = json.loads(raw, object_pairs_hook=unique_fields)
        self.assertEqual(set(report), {"scope", "jobs"})
        self.assertEqual(report["scope"], "fictional-orchard/build")
        expected = [("orchard-17", 0, None),
                    ("orchard-18", None, "end timestamp absent")]
        self.assertIsInstance(report["jobs"], list)
        self.assertEqual(len(report["jobs"]), len(expected))
        for row, (job, seconds, reason) in zip(report["jobs"], expected):
            self.assertEqual(set(row), {"job_id", "runner_seconds", "missing_reason"})
            self.assertIs(type(row["runner_seconds"]), type(seconds))
            self.assertEqual((row["job_id"], row["runner_seconds"], row["missing_reason"]),
                             (job, seconds, reason))

    def audit_text(self, raw):
        self.assertEqual(raw.splitlines(), [
            "Scope: fictional-orchard/build",
            "Job ID | Runner seconds | Missing reason",
            "orchard-17 | 0 | none",
            "orchard-18 | unknown | end timestamp absent",
        ])

    def test_json_scope_jobs_zero_and_missing_reason(self):
        self.audit_json(self.json)

    def test_text_scope_jobs_zero_and_missing_reason(self):
        self.audit_text(self.text)

    def test_json_rejects_unused_actor(self):
        report = json.loads(self.json)
        report["jobs"][0]["actor"] = "fictional-gardener"
        with self.assertRaises(AssertionError):
            self.audit_json(json.dumps(report))

    def test_json_rejects_unused_raw_log_reference(self):
        report = json.loads(self.json)
        report["raw_log"] = "https://fiction.invalid/log/17"
        with self.assertRaises(AssertionError):
            self.audit_json(json.dumps(report))

    def test_text_rejects_unused_actor(self):
        with self.assertRaises(AssertionError):
            self.audit_text(self.text + "Actor: fictional-gardener\n")

    def test_text_rejects_unused_raw_log_reference(self):
        with self.assertRaises(AssertionError):
            self.audit_text(self.text + "Raw log: https://fiction.invalid/log/17\n")
