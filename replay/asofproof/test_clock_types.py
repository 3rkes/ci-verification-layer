"""Synthetic replay clock controls for sealing and scoring."""
import unittest

from proof import misses, seal
from test_pr_identity import LEDGER, PRIOR, REPORT


INVALID = (False, True, None, 0.5, 1.0, float("nan"), float("inf"), float("-inf"), "1")
TICK_ERROR = "tick must be an integer"


class ClockTypes(unittest.TestCase):
    def test_seal_checks_both_clocks_before_comparison(self):
        for bad in INVALID:
            with self.subTest(tick=bad), self.assertRaisesRegex(ValueError, TICK_ERROR):
                seal(1, bad, ("parser",), ())
            with self.subTest(available=bad), self.assertRaisesRegex(ValueError, TICK_ERROR):
                seal(1, 10, ("parser",), (PRIOR._replace(available=bad),))

    def test_score_checks_each_clock_even_when_all_pass(self):
        decision = seal(1, 10, ("parser",), (PRIOR,))
        passing = REPORT._replace(rows=tuple((occ, test, "pass")
                                             for occ, test, _ in REPORT.rows))
        self.assertEqual(misses(decision, passing, LEDGER), ())
        for report in (REPORT, passing):
            for bad in INVALID:
                training = (PRIOR._replace(available=bad),)
                for field, snapshot, run, ledger in (
                    ("seal", decision._replace(sealed_at=bad), report, LEDGER),
                    ("training", decision._replace(training=training), report, LEDGER),
                    ("ledger", decision, report, LEDGER._replace(sealed_at=bad)),
                    ("start", decision, report._replace(started=bad), LEDGER),
                    ("report", decision, report._replace(reported=bad), LEDGER),
                ):
                    with self.subTest(field=field, tick=bad, passing=report == passing):
                        with self.assertRaisesRegex(ValueError, TICK_ERROR):
                            misses(snapshot, run, ledger)

    def test_exact_cutoffs_keep_both_failures_before_retry(self):
        with self.assertRaisesRegex(ValueError, "training unavailable"):
            seal(1, 10, ("parser",), (PRIOR._replace(available=10),))
        decision = seal(1, 10, ("parser",), (PRIOR._replace(available=9),))
        report = REPORT._replace(reported=REPORT.started)
        with self.assertRaisesRegex(ValueError, "chronology"):
            misses(decision._replace(sealed_at=report.started), report, LEDGER)
        with self.assertRaisesRegex(ValueError, "ledger must precede"):
            misses(decision, report, LEDGER._replace(sealed_at=report.started))
        self.assertEqual(misses(decision, report, LEDGER), (
            (1, "full", 1, "a", "parser"),
            (1, "full", 1, "b", "parser"),
        ))
