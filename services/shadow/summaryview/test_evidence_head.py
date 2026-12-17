import unittest
from collections import UserString

from summary import JoinedEvidence, Miss, render


class HeadString(str):
    pass


def evidence(head):
    misses = (Miss("ledger", 1), Miss("ledger", 2))
    return JoinedEvidence(head, True, misses, ("ledger", "cart"), ("cart",))


class EvidenceHeadTests(unittest.TestCase):
    def test_equal_non_string_evidence_head_withholds_details(self):
        for length in (40, 64):
            head = "a" * length
            for wrapper in (UserString, HeadString):
                with self.subTest(length=length, wrapper=wrapper.__name__):
                    self.assertEqual(
                        render(head, evidence(wrapper(head))),
                        f"Shadow summary for {head}\nEvidence missing. Total misses unknown.",
                    )

    def test_matching_plain_heads_preserve_both_failed_attempts(self):
        for length in (40, 64):
            with self.subTest(length=length):
                head = "a" * length
                self.assertEqual(
                    render(head, evidence(head)),
                    f"Shadow summary for {head}\n"
                    "Would run 1 of 2 tests.\n"
                    "Verified: 2 misses.\n"
                    "- ledger, attempt 1, classification: unknown\n"
                    "- ledger, attempt 2 (retry), classification: unknown",
                )

    def test_unequal_plain_heads_withhold_details(self):
        for length in (40, 64):
            with self.subTest(length=length):
                head = "a" * length
                self.assertEqual(
                    render(head, evidence("b" * length)),
                    f"Shadow summary for {head}\nEvidence missing. Total misses unknown.",
                )
