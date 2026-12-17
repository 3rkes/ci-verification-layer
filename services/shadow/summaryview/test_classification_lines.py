import unittest

from summary import JoinedEvidence, Miss, render


HEAD = "a" * 40


class ClassificationLineTests(unittest.TestCase):
    def test_line_boundaries_and_literal_escapes_on_failed_retries(self):
        boundaries = "\r\n\v\f\x1c\x1d\x1e\x85\u2028\u2029"
        literal = r"\r\n\v\f\x1c\x1d\x1e\x85\u2028\u2029"
        misses = (
            Miss("ledger", 1, "flaky"),
            Miss("ledger", 2, boundaries),
            Miss("ledger", 3, "note" + boundaries + literal),
        )
        evidence = JoinedEvidence(HEAD, True, misses, ("ledger", "cart"), ("cart",))
        expected = [
            f"Shadow summary for {HEAD}",
            "Would run 1 of 2 tests.",
            "Verified: 3 misses.",
            "- ledger, attempt 1, classification: flaky",
            "- ledger, attempt 2 (retry), classification: unknown",
            r"- ledger, attempt 3 (retry), classification: note\r\n\v\f\x1c\x1d\x1e\x85\u2028\u2029"
            r"\\r\\n\\v\\f\\x1c\\x1d\\x1e\\x85\\u2028\\u2029",
        ]
        output = render(HEAD, evidence)
        self.assertEqual(output.splitlines(), expected)
        self.assertEqual(output, "\n".join(expected))

    def test_ordinary_classifications_unchanged(self):
        for value in ("unknown", "flaky", "non_flaky", "café 東京"):
            with self.subTest(value=value):
                evidence = JoinedEvidence(HEAD, False, (Miss("ledger", 1, value),))
                self.assertEqual(
                    render(HEAD, evidence),
                    f"Shadow summary for {HEAD}\n"
                    "Evidence incomplete. At least 1 known miss.\n"
                    f"- ledger, attempt 1, classification: {value}",
                )
