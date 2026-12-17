"""Synthetic training outcomes at seal and comparison time."""
import unittest
from types import SimpleNamespace

from proof import misses, seal
from test_pr_identity import LEDGER, PRIOR, REPORT


def invalid_rows():
    for value in (0, 1, 0.0, 1.0, "", "false", "true", None):
        yield PRIOR._replace(failed=value)
    yield SimpleNamespace(pr=2, occurrence="old", available=3, test="parser")


class TrainingOutcomes(unittest.TestCase):
    def test_seal_rejects_numeric_string_and_missing_outcomes(self):
        other = PRIOR._replace(occurrence="other", test="writer")
        for row in invalid_rows():
            with self.subTest(row=row), self.assertRaisesRegex(ValueError, "training outcome"):
                seal(1, 10, ("parser",), (other, row))

    def test_scoring_rejects_numeric_string_and_missing_outcomes(self):
        decision = seal(1, 10, ("parser",), (PRIOR,))
        passing = REPORT._replace(rows=tuple((occ, test, "pass")
                                             for occ, test, _ in REPORT.rows))
        for row in invalid_rows():
            snapshot = decision._replace(training=(row,))
            for report in (REPORT, passing):
                with self.subTest(row=row, report=report):
                    with self.assertRaisesRegex(ValueError, "training outcome"):
                        misses(snapshot, report, LEDGER)

    def test_false_keeps_both_misses_before_passing_retry(self):
        decision = seal(1, 10, ("parser",), (PRIOR._replace(failed=False),))
        self.assertEqual(decision.choices, (("parser", False, ("no prior failure",)),))
        self.assertEqual(misses(decision, REPORT, LEDGER), (
            (1, "full", 1, "a", "parser"),
            (1, "full", 1, "b", "parser"),
        ))

    def test_true_keeps_prior_failure_source(self):
        decision = seal(1, 10, ("parser",), (PRIOR._replace(failed=True),))
        self.assertEqual(decision.choices, (("parser", True, ("prior failure", 2, "old")),))
        self.assertEqual(misses(decision, REPORT, LEDGER), ())
