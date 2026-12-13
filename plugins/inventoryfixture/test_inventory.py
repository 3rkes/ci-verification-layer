import unittest

from inventory import Discovery, discover


# Independently authored manifest and fake discovery stream.
EXPECTED = {"case-a": "suite[p:0]", "case-b": "suite[p:1]"}
A = ("case-a", "suite[p:0]")
B = ("case-b", "suite[p:1]")


class InventoryTest(unittest.TestCase):
    def test_exact_bindings_in_any_order(self):
        self.assertEqual(discover(EXPECTED, [B, A], finished=True), Discovery(2, True))

    def test_incomplete(self):
        examples = [
            ("duplicate", [A, B, B], True, 2),
            ("two cases share ID", [A, (B[0], A[1])], True, 2),
            ("two IDs share case", [A, (A[0], B[1])], True, 1),
            ("missing case", [A, (None, B[1])], True, 1),
            ("missing ID", [A, (B[0], "")], True, 1),
            ("missing row", [A], True, 1),
            ("unexpected row", [A, B, ("case-c", "suite[p:2]")], True, 3),
            ("swapped IDs", [(A[0], B[1]), (B[0], A[1])], True, 2),
            ("unfinished", [A, B], False, 2),
        ]
        for reason, rows, finished, count in examples:
            with self.subTest(reason=reason):
                self.assertEqual(discover(EXPECTED, rows, finished=finished),
                                 Discovery(count, False))

    def test_unknown_manifest(self):
        self.assertFalse(discover(None, [A, B], finished=True).complete)
