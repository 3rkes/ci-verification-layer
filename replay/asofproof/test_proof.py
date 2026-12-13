"""Simulated controls for the stand-alone as-of proof."""
from itertools import permutations
import unittest

from proof import Evidence, FullRun, misses, seal


TRAINING = (
    Evidence(5, "old", 3, "parser", True),
    Evidence(6, "tie-a", 7, "parser", True),
    Evidence(6, "tie-b", 7, "parser", True),
    Evidence(4, "clean", 8, "writer", False),
)
TESTS = ("writer", "parser")
# Independent, literal full-suite evidence, including a passing writer retry.
FULL = FullRun(9, "full-19", 2, 11, 12, (
    ("row-8", "parser", "fail"),
    ("row-3", "writer", "fail"),
    ("row-7", "writer", "pass"),
))
EXPECTED = ((9, "full-19", 2, "row-3", "writer"),)


class AsOfProof(unittest.TestCase):
    def test_canonical_inputs_and_reasons(self):
        first = seal(9, 10, TESTS, TRAINING)
        self.assertEqual(first.choices, (
            ("parser", True, ("prior failure", 6, "tie-b")),
            ("writer", False, ("no prior failure",)),
        ))
        for rows in permutations(TRAINING):
            for tests in permutations(TESTS):
                self.assertEqual(seal(9, 10, tests, rows), first)

    def test_snapshot_owns_effective_inputs(self):
        tests, training = list(TESTS), list(TRAINING)
        original = seal(9, 10, tests, training)
        tests.clear()
        training[-1] = training[-1]._replace(failed=True)
        self.assertEqual(original.inventory, tuple(sorted(TESTS)))
        self.assertEqual(original.training, tuple(sorted(TRAINING)))
        self.assertNotEqual(seal(9, 10, TESTS, training).choices, original.choices)

    def test_reject_leakage(self):
        for pr, available, reason in ((8, 11, "unavailable"), (8, 10, "unavailable"),
                                      (9, 1, "scored PR")):
            with self.subTest(pr=pr, available=available), self.assertRaisesRegex(ValueError, reason):
                seal(9, 10, TESTS, (*TRAINING, Evidence(pr, "leak", available, "writer", True)))

    def test_independent_oracle(self):
        decision = seal(9, 10, TESTS, TRAINING)
        for rows in permutations(FULL.rows):
            self.assertEqual(misses(decision, FULL._replace(rows=rows)), EXPECTED)
        passing = tuple((occ, test, "pass") for occ, test, _ in FULL.rows)
        self.assertEqual(misses(decision, FULL._replace(rows=passing)), ())
        self.assertEqual(decision, seal(9, 10, TESTS, TRAINING))

    def test_reject_unusable_report(self):
        decision = seal(9, 10, TESTS, TRAINING)
        for report in (FULL._replace(pr=8), FULL._replace(started=10),
                       FULL._replace(started=9), FULL._replace(reported=10),
                       FULL._replace(rows=FULL.rows[1:]),
                       FULL._replace(rows=FULL.rows + (FULL.rows[1],))):
            with self.subTest(report=report), self.assertRaises(ValueError):
                misses(decision, report)
