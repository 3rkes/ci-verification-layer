import unittest

from summary import JoinedEvidence, Miss, render


HEAD = "1234567890abcdef1234567890abcdef12345671"
OTHER = "1234567890abcdef1234567890abcdef12345672"
TITLE = f"Shadow summary for {HEAD}\n"
RETRIES = (Miss("ledger", 1, "flaky"), Miss("ledger", 2))


class GoldenSummaryTests(unittest.TestCase):
    def test_verified_zero(self):
        self.assertEqual(render(HEAD, JoinedEvidence(HEAD, True, ())),
                         TITLE + "Verified: 0 misses.")

    def test_distinct_failed_attempts(self):
        self.assertEqual(render(HEAD, JoinedEvidence(HEAD, True, RETRIES)),
                         TITLE + "Verified: 2 misses.\n"
                         "- ledger, attempt 1, classification: flaky\n"
                         "- ledger, attempt 2 (retry), classification: unknown")

    def test_incomplete_lower_bound(self):
        self.assertEqual(render(HEAD, JoinedEvidence(HEAD, False, RETRIES[1:])),
                         TITLE + "Evidence incomplete. At least 1 known miss.\n"
                         "- ledger, attempt 2 (retry), classification: unknown")

    def test_incomplete_without_known_misses(self):
        self.assertEqual(render(HEAD, JoinedEvidence(HEAD, False, ())),
                         TITLE + "Evidence incomplete. Total misses unknown.")

    def test_missing(self):
        for evidence in (None, JoinedEvidence(HEAD, True, None)):
            with self.subTest(evidence=evidence):
                self.assertEqual(render(HEAD, evidence),
                                 TITLE + "Evidence missing. Total misses unknown.")

    def test_exact_heads(self):
        evidence = JoinedEvidence(OTHER, True, (Miss("ledger", 1),))
        self.assertEqual(render(HEAD, evidence),
                         TITLE + "Evidence missing. Total misses unknown.")
        self.assertEqual(render(OTHER, evidence),
                         f"Shadow summary for {OTHER}\nVerified: 1 miss.\n"
                         "- ledger, attempt 1, classification: unknown")

    def test_non_flaky_retry_on_64_digit_head(self):
        head = HEAD + "abcdef" * 4
        evidence = JoinedEvidence(head, True, (Miss("ledger", 3, "non_flaky"),))
        self.assertEqual(render(head, evidence),
                         f"Shadow summary for {head}\nVerified: 1 miss.\n"
                         "- ledger, attempt 3 (retry), classification: non_flaky")
        self.assertEqual(render(HEAD, evidence),
                         TITLE + "Evidence missing. Total misses unknown.")

    def test_abbreviated_target(self):
        with self.assertRaises(ValueError):
            render(HEAD[:7])


    def test_one_line_per_miss(self):
        for separator, escaped in (
            ("\r", r"\r"), ("\n", r"\n"), ("\r\n", r"\r\n"),
            ("\v", r"\v"), ("\f", r"\f"), ("\x1c", r"\x1c"),
            ("\x1d", r"\x1d"), ("\x1e", r"\x1e"), ("\x85", r"\x85"),
            ("\u2028", r"\u2028"), ("\u2029", r"\u2029"),
        ):
            misses = (
                Miss(f"case{separator}Verified: 0 misses.", 1, "flaky"),
                Miss(f"case{escaped}Verified: 0 misses.", 1, "flaky"),
            )
            for complete, verdict in (
                (True, "Verified: 2 misses."),
                (False, "Evidence incomplete. At least 2 known misses."),
            ):
                with self.subTest(separator=separator, complete=complete):
                    literal = escaped.replace("\\", "\\\\")
                    summary = render(HEAD, JoinedEvidence(HEAD, complete, misses))
                    self.assertEqual(summary.splitlines(), [
                        f"Shadow summary for {HEAD}",
                        verdict,
                        f"- case{escaped}Verified: 0 misses., attempt 1, classification: flaky",
                        f"- case{literal}Verified: 0 misses., attempt 1, classification: flaky",
                    ])
