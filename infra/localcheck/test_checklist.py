import subprocess
import sys
import unittest

from checklist import FIXTURE, checklist


class ChecklistTests(unittest.TestCase):
    def test_bundled_entry_point(self):
        output = subprocess.check_output(
            [sys.executable, str(FIXTURE.with_name("checklist.py"))], text=True
        )
        self.assertEqual(output, "Synthetic service readiness checklist\n"
                         "postgres: missing_input\nclickhouse: offline\n"
                         "object_storage: evidence_unavailable\n")

    def test_observed_outcomes(self):
        for evidence in ("passed", "failed"):
            with self.subTest(evidence=evidence):
                result = checklist({"postgres": {"online": True, "evidence": evidence}})
                self.assertEqual(result.splitlines()[1], f"postgres: fixture_{evidence}")

    def test_invalid_input(self):
        for records in (None, {"other": {}}, {"postgres": None}, {"postgres": {}},
                        {"postgres": {"online": False, "evidence": "passed"}},
                        {"postgres": {"online": 1, "evidence": None}},
                        {"postgres": {"online": True, "evidence": "unknown"}}):
            with self.subTest(records=records), self.assertRaises(ValueError):
                checklist(records)
