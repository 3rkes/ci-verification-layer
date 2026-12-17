"""Synthetic test identity controls for sealing and scoring."""
import unittest

from proof import FullRun, OccurrenceLedger, misses, seal
from test_pr_identity import LEDGER, PRIOR, REPORT


class TestIdentity(unittest.TestCase):
    def test_test_identity_at_every_replay_boundary(self):
        decision = seal(1, 10, ("parser",), (PRIOR,))
        error = "test name must be a nonblank string"
        for bad in ("", " \t\n", None, True, 7, b"parser"):
            # Tie the training sort keys so sorting first would compare names.
            training = (PRIOR, PRIOR._replace(test=bad))
            inventory = ("parser", bad)
            with self.subTest(boundary="training", bad=bad), self.assertRaisesRegex(ValueError, error):
                seal(1, 10, decision.inventory, iter(training))
            with self.subTest(boundary="inventory", bad=bad), self.assertRaisesRegex(ValueError, error):
                seal(1, 10, iter(inventory), (PRIOR,))
            report = REPORT._replace(rows=REPORT.rows[:2] + (("c", bad, "pass"),))
            ledger = LEDGER._replace(occurrences=frozenset({
                ("a", "parser"), ("b", "parser"), ("c", bad),
            }))
            with self.subTest(boundary="report", bad=bad), self.assertRaisesRegex(ValueError, error):
                misses(decision, report, LEDGER)
            with self.subTest(boundary="ledger", bad=bad), self.assertRaisesRegex(ValueError, error):
                misses(decision, REPORT, ledger)

    def test_opaque_test_names_preserve_failed_retries(self):
        omitted = " Parser "
        for selected in ("Parser", " parser "):
            with self.subTest(selected=selected):
                prior = PRIOR._replace(test=selected, failed=True)
                decision = seal(1, 10, iter((selected, omitted)), (prior,))
                report = FullRun(1, "full", 1, 11, 12, (
                    ("b", omitted, "fail"),
                    ("a", omitted, "fail"),
                    ("c", omitted, "pass"),
                    ("d", selected, "fail"),
                ))
                ledger = OccurrenceLedger(1, "full", 1, 10, frozenset({
                    ("a", omitted), ("b", omitted), ("c", omitted), ("d", selected),
                }))
                self.assertEqual(misses(decision, report, ledger), (
                    (1, "full", 1, "a", omitted),
                    (1, "full", 1, "b", omitted),
                ))
