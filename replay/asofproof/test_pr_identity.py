"""Synthetic PR identity controls for sealing and scoring."""
import unittest

from proof import Evidence, FullRun, OccurrenceLedger, misses, seal


INVALID = (True, False, 1.0, 0, -1)
PR_ERROR = "PR must be a positive integer"
PRIOR = Evidence(2, "old", 3, "parser", False)
REPORT = FullRun(1, "full", 1, 11, 12, (
    ("a", "parser", "fail"),
    ("b", "parser", "fail"),
    ("c", "parser", "pass"),
))
LEDGER = OccurrenceLedger(1, "full", 1, 10, frozenset({
    ("a", "parser"), ("b", "parser"), ("c", "parser"),
}))


class PRIdentity(unittest.TestCase):
    def test_seal_validates_before_sorting_or_comparing(self):
        for invalid in (*INVALID, None):
            for scored, prior in ((invalid, 3), (1, invalid), (invalid, invalid)):
                with self.subTest(scored=scored, prior=prior):
                    training = (PRIOR, PRIOR._replace(pr=prior, occurrence="other"))
                    with self.assertRaisesRegex(ValueError, PR_ERROR):
                        seal(scored, 10, ("parser",), iter(training))

    def test_reject_invalid_pr_even_on_matching_or_passing_records(self):
        decision = seal(1, 10, ("parser",), (PRIOR,))
        passing = REPORT._replace(rows=tuple((occ, test, "pass")
                                             for occ, test, _ in REPORT.rows))
        self.assertEqual(misses(decision, passing, LEDGER), ())
        for report in (REPORT, passing):
            for bad in INVALID:
                for scored, prior, reported, scheduled in (
                    (bad, 2, 1, 1), (1, bad, 1, 1), (1, 2, bad, 1), (1, 2, 1, bad),
                    (bad, 2, bad, bad), (bad, bad, bad, bad),
                ):
                    training = (PRIOR._replace(pr=prior),)
                    snapshot = decision._replace(pr=scored, training=training)
                    with self.subTest(snapshot=snapshot, report=report, reported=reported,
                                      scheduled=scheduled):
                        with self.assertRaisesRegex(ValueError, PR_ERROR):
                            misses(snapshot, report._replace(pr=reported),
                                   LEDGER._replace(pr=scheduled))

    def test_repeated_failures_require_exact_occurrences(self):
        decision = seal(1, 10, ("parser",), (PRIOR,))
        self.assertEqual(misses(decision, REPORT, LEDGER), (
            (1, "full", 1, "a", "parser"),
            (1, "full", 1, "b", "parser"),
        ))
        for rows in (REPORT.rows[1:], REPORT.rows + (("extra", "parser", "pass"),)):
            with self.subTest(rows=rows), self.assertRaisesRegex(ValueError, "occurrence"):
                misses(decision, REPORT._replace(rows=rows), LEDGER)
