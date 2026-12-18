import unittest
from types import SimpleNamespace

from summary import JoinedEvidence, Miss, render


HEAD = "1234567890abcdef1234567890abcdef12345671"
OTHER = "1234567890abcdef1234567890abcdef12345672"
TITLE = f"Shadow summary for {HEAD}\n"
RETRIES = (Miss("ledger", 1, "flaky"), Miss("ledger", 2))


class GoldenSummaryTests(unittest.TestCase):
    def test_verified_zero(self):
        self.assertEqual(render(HEAD, JoinedEvidence(HEAD, True, ())),
                         TITLE + "Verified: 0 misses.")

    def test_miss_collection_controls_certainty(self):
        proposal = TITLE + "Would run 1 of 2 tests.\n"
        unknown = "Evidence incomplete. Total misses unknown."
        details = ("\n- ledger, attempt 1, classification: flaky"
                   "\n- ledger, attempt 2 (retry), classification: unknown")
        for misses, verdict in (
            (None, "Evidence missing. Total misses unknown."),
            ({}, unknown),
            ("", unknown),
            ("ledger", unknown),
            (42, unknown),
            ([], unknown),
            (list(RETRIES), "Evidence incomplete. At least 2 known misses." + details),
            ((), "Verified: 0 misses."),
            (RETRIES, "Verified: 2 misses." + details),
        ):
            with self.subTest(misses=misses):
                evidence = JoinedEvidence(HEAD, True, misses, ("ledger", "cart"), ("cart",))
                self.assertEqual(render(HEAD, evidence), proposal + verdict)

    def test_distinct_failed_attempts(self):
        self.assertEqual(render(HEAD, JoinedEvidence(HEAD, True, RETRIES)),
                         TITLE + "Verified: 2 misses.\n"
                         "- ledger, attempt 1, classification: flaky\n"
                         "- ledger, attempt 2 (retry), classification: unknown")

    def test_invalid_classification_preserves_verified_misses(self):
        test = "ledger\nentry"
        original = Miss(test, 1, " flaky\nreview ")
        details = ("\n- ledger\\nentry, attempt 1, classification:  flaky\\nreview "
                   "\n- ledger\\nentry, attempt 2 (retry), classification: unknown")
        for retry in (
            SimpleNamespace(test=test, attempt=2),
            Miss(test, 2, None),
            Miss(test, 2, 42),
            Miss(test, 2, ""),
            Miss(test, 2, " \t "),
            Miss(test, 2, "\n"),
            Miss(test, 2, "\r\n\u2028\u2029"),
        ):
            for complete, verdict in (
                (True, "Verified: 2 misses."),
                (False, "Evidence incomplete. At least 2 known misses."),
            ):
                with self.subTest(retry=retry, complete=complete):
                    evidence = JoinedEvidence(HEAD, complete, (original, retry))
                    self.assertEqual(render(HEAD, evidence), TITLE + verdict + details)

    def test_invalid_attempt_with_confirmed_retries(self):
        class Attempt(int):
            pass

        invalid = tuple(Miss("ledger", attempt)
                        for attempt in (True, 0, -1, 1.5, None, Attempt(2)))
        invalid += (SimpleNamespace(test="ledger", flaky_classification="unknown"),)
        mixed = (RETRIES[0], *invalid, RETRIES[1])
        details = ("\n- ledger, attempt 1, classification: flaky"
                   "\n- ledger, attempt 2 (retry), classification: unknown")
        warning = "\n7 rows with invalid attempts."
        for complete, misses, verdict in (
            (True, mixed, "Evidence incomplete. At least 2 known misses." + warning + details),
            (False, mixed, "Evidence incomplete. At least 2 known misses." + warning + details),
            (True, invalid, "Evidence incomplete. Total misses unknown." + warning),
            (True, RETRIES, "Verified: 2 misses." + details),
        ):
            with self.subTest(complete=complete, misses=misses):
                evidence = JoinedEvidence(HEAD, complete, misses, ("cart", "ledger"), ("cart",))
                self.assertEqual(render(HEAD, evidence),
                                 TITLE + "Would run 1 of 2 tests.\n" + verdict)

    def test_invalid_miss_identity_preserves_known_retries(self):
        class TestID(str):
            pass

        first, retry = Miss(" ledger ", 1, "flaky"), Miss(" ledger ", 2)
        details = ("\n-  ledger , attempt 1, classification: flaky"
                   "\n-  ledger , attempt 2 (retry), classification: unknown")
        for expected, selected, prefix in (
            (None, None, TITLE),
            (("cart", " ledger "), ("cart",), TITLE + "Would run 1 of 2 tests.\n"),
        ):
            clean = JoinedEvidence(HEAD, True, (first, retry), expected, selected)
            self.assertEqual(render(HEAD, clean), prefix + "Verified: 2 misses." + details)
            for identity in ("", "  ", None, [], TestID(" ledger ")):
                bad = Miss(identity, 1)
                for misses, verdict in (
                    ((bad,), "Evidence incomplete. Total misses unknown."),
                    ((first, bad, retry), "Evidence incomplete. At least 2 known misses." + details),
                ):
                    with self.subTest(expected=expected, misses=misses):
                        evidence = JoinedEvidence(HEAD, True, misses, expected, selected)
                        self.assertEqual(render(HEAD, evidence), prefix + verdict)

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

    def test_null_revision_cannot_certify_shadow_totals(self):
        for length in (40, 64):
            null = "0" * length
            head = null[:-1] + "1"
            for evidence in (None, JoinedEvidence(null, True, ()),
                             JoinedEvidence(null, True, RETRIES, ("ledger",), ())):
                with self.subTest(length=length, evidence=evidence):
                    with self.assertRaises(ValueError):
                        render(null, evidence)
                    self.assertEqual(render(head, evidence),
                                     f"Shadow summary for {head}\n"
                                     "Evidence missing. Total misses unknown.")
            with self.subTest(valid_head=head):
                self.assertEqual(render(head, JoinedEvidence(head, True, ())),
                                 f"Shadow summary for {head}\nVerified: 0 misses.")

    def test_abbreviated_target(self):
        with self.assertRaises(ValueError):
            render(HEAD[:7])

    def test_rejects_non_plain_string_heads(self):
        class HeadString(str):
            pass

        for head in (list(HEAD), tuple(HEAD), HEAD.encode(), 123, None, HeadString(HEAD)):
            with self.subTest(head_type=type(head).__name__):
                with self.assertRaises(ValueError):
                    render(head)

    def test_accepts_full_lowercase_string_heads(self):
        for head in (HEAD, "0123456789abcdef" * 4):
            with self.subTest(length=len(head)):
                evidence = JoinedEvidence(head, True, (Miss("ledger", 1, "flaky"),))
                self.assertEqual(render(head, evidence),
                                 f"Shadow summary for {head}\nVerified: 1 miss.\n"
                                 "- ledger, attempt 1, classification: flaky")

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


class ProposedCountTests(unittest.TestCase):
    inventory = ("ledger", "cart", "orders")

    def test_retries_count_as_misses_only(self):
        evidence = JoinedEvidence(HEAD, True, RETRIES, self.inventory, ("cart",))
        self.assertEqual(render(HEAD, evidence),
                         TITLE + "Would run 1 of 3 tests.\n"
                         "Verified: 2 misses.\n"
                         "- ledger, attempt 1, classification: flaky\n"
                         "- ledger, attempt 2 (retry), classification: unknown")

    def test_empty_and_all_selected(self):
        empty = JoinedEvidence(HEAD, True, (), self.inventory, ())
        full = JoinedEvidence(HEAD, True, (), self.inventory, self.inventory)
        self.assertEqual(render(HEAD, empty),
                         TITLE + "Would run 0 of 3 tests.\nVerified: 0 misses.")
        self.assertEqual(render(HEAD, full),
                         TITLE + "Would run 3 of 3 tests.\nVerified: 0 misses.")

    def test_missing_identity_inputs(self):
        for expected, selected in ((None, ("cart",)), (self.inventory, None)):
            with self.subTest(expected=expected, selected=selected):
                evidence = JoinedEvidence(HEAD, True, (), expected, selected)
                self.assertEqual(render(HEAD, evidence), TITLE + "Verified: 0 misses.")

    def test_partial_miss_evidence(self):
        evidence = JoinedEvidence(HEAD, False, RETRIES[:1], self.inventory, ("cart",))
        self.assertEqual(render(HEAD, evidence),
                         TITLE + "Would run 1 of 3 tests.\n"
                         "Evidence incomplete. At least 1 known miss.\n"
                         "- ledger, attempt 1, classification: flaky")
        incomplete = JoinedEvidence(HEAD, False, (), self.inventory, ("cart",))
        self.assertEqual(render(HEAD, incomplete),
                         TITLE + "Would run 1 of 3 tests.\n"
                         "Evidence incomplete. Total misses unknown.")
        missing = JoinedEvidence(HEAD, True, None, self.inventory, ("cart",))
        self.assertEqual(render(HEAD, missing),
                         TITLE + "Would run 1 of 3 tests.\n"
                         "Evidence missing. Total misses unknown.")

    def test_wrong_head_hides_proposal_and_misses(self):
        stale = JoinedEvidence(OTHER, True, RETRIES, self.inventory, ("cart",))
        self.assertEqual(render(HEAD, stale),
                         TITLE + "Evidence missing. Total misses unknown.")

    def test_invalid_ids_preserve_misses(self):
        for expected, selected in (
            (self.inventory + ("cart",), ("cart",)),
            (self.inventory + (" ",), ("cart",)),
            (self.inventory, ("cart", "cart")),
            (self.inventory, ("",)),
            (self.inventory, ("outside",)),
            (self.inventory, ("Cart",)),
            (self.inventory, ("cart ",)),
        ):
            with self.subTest(expected=expected, selected=selected):
                evidence = JoinedEvidence(HEAD, True, RETRIES, expected, selected)
                self.assertEqual(render(HEAD, evidence),
                                 TITLE + "Verified: 2 misses.\n"
                                 "- ledger, attempt 1, classification: flaky\n"
                                 "- ledger, attempt 2 (retry), classification: unknown")

    def test_expected_string_subclass_preserves_misses(self):
        self._check_invalid_proposal(lambda bad: (("cart", bad), ("ledger",)))

    def test_selected_string_subclass_preserves_misses(self):
        self._check_invalid_proposal(lambda bad: (self.inventory, ("cart", bad)))

    def _check_invalid_proposal(self, inventories):
        class ProposalID(str):
            pass

        class UnhashableID(str):
            __hash__ = None

        details = ("- ledger, attempt 1, classification: flaky\n"
                   "- ledger, attempt 2 (retry), classification: unknown")
        for kind in (ProposalID, UnhashableID):
            expected, selected = inventories(kind("ledger"))
            for complete, misses, verdict in (
                (True, RETRIES, "Verified: 2 misses.\n" + details),
                (False, RETRIES, "Evidence incomplete. At least 2 known misses.\n" + details),
                (False, (), "Evidence incomplete. Total misses unknown."),
                (True, None, "Evidence missing. Total misses unknown."),
                (True, (), "Verified: 0 misses."),
            ):
                with self.subTest(kind=kind.__name__, complete=complete, misses=misses):
                    evidence = JoinedEvidence(HEAD, complete, misses, expected, selected)
                    self.assertEqual(render(HEAD, evidence), TITLE + verdict)

    def test_opaque_ids_remain_distinct(self):
        evidence = JoinedEvidence(HEAD, True, (), ("cart", "Cart", "cart "), ("cart ",))
        self.assertEqual(render(HEAD, evidence),
                         TITLE + "Would run 1 of 3 tests.\nVerified: 0 misses.")

    def test_contradictions_keep_proposal_and_detail(self):
        for test, selected, proposed in (
            ("cart", ("cart",), 1),
            ("outside", ("cart",), 1),
            ("Ledger", ("cart",), 1),
            (" ledger ", ("cart",), 1),
            ("cart", self.inventory, 3),
        ):
            with self.subTest(test=test, selected=selected):
                evidence = JoinedEvidence(HEAD, True, (Miss(test, 1),),
                                          self.inventory, selected)
                self.assertEqual(render(HEAD, evidence),
                                 TITLE + f"Would run {proposed} of 3 tests.\n"
                                 "Evidence incomplete. At least 0 known misses. "
                                 "1 row conflicts with the proposal.\n"
                                 f"- {test}, attempt 1, classification: unknown")

    def test_conflict_between_omitted_attempts(self):
        misses = (Miss("cart\nitem", 1, "non_flaky"),
                  Miss(r"cart\nitem", 1, "flaky"),
                  Miss("cart\nitem", 2))
        evidence = JoinedEvidence(HEAD, True, misses,
                                  ("cart\nitem", r"cart\nitem"), (r"cart\nitem",))
        self.assertEqual(render(HEAD, evidence),
                         TITLE + "Would run 1 of 2 tests.\n"
                         "Evidence incomplete. At least 2 known misses. "
                         "1 row conflicts with the proposal.\n"
                         "- cart\\nitem, attempt 1, classification: non_flaky\n"
                         "- cart\\\\nitem, attempt 1, classification: flaky\n"
                         "- cart\\nitem, attempt 2 (retry), classification: unknown")

    def test_exact_omission_and_multiple_conflicts(self):
        misses = (Miss(" Cart ", 1), Miss("cart", 1), Miss("Cart", 1))
        evidence = JoinedEvidence(HEAD, True, misses, (" Cart ", "cart"), ("cart",))
        self.assertEqual(render(HEAD, evidence),
                         TITLE + "Would run 1 of 2 tests.\n"
                         "Evidence incomplete. At least 1 known miss. "
                         "2 rows conflict with the proposal.\n"
                         "-  Cart , attempt 1, classification: unknown\n"
                         "- cart, attempt 1, classification: unknown\n"
                         "- Cart, attempt 1, classification: unknown")
