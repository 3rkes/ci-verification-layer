"""Simulated controls for the stand-alone as-of proof."""
from itertools import permutations
import unittest

from proof import Evidence, FullRun, OccurrenceLedger, misses, seal


TRAINING = (
    Evidence(5, "old", 3, "parser", True),
    Evidence(6, "tie-a", 7, "parser", True),
    Evidence(6, "tie-b", 7, "parser", True),
    Evidence(4, "clean", 8, "writer", False),
)
TESTS = ("writer", "parser")
# Scheduled occurrence identities are fixed before the synthetic run.
LEDGER = OccurrenceLedger(9, "full-19", 2, 10, frozenset({
    ("row-3", "writer"), ("row-7", "writer"), ("row-8", "parser"),
}))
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

    def test_training_reason_requires_identifiable_source(self):
        tied = (Evidence(6, "01", 7, "parser", True),
                Evidence(6, "1", 7, "parser", True))
        for rows in permutations(tied):
            decision = seal(9, 10, TESTS, rows)
            self.assertEqual(decision.training, tied)
            self.assertEqual(decision.choices, (
                ("parser", True, ("prior failure", 6, "1")),
                ("writer", False, ("no prior failure",)),
            ))
            self.assertEqual(misses(decision, FULL, LEDGER), EXPECTED)

        for row in (Evidence(7, "new", 8, "parser", True), TRAINING[0], TRAINING[-1]):
            valid = seal(9, 10, TESTS, (*tied, row))
            for occ in ("", "   ", False, True, 1, 1.5, []):
                training = (*tied, row._replace(occurrence=occ))
                with self.subTest(row=row, occ=occ):
                    with self.assertRaisesRegex(ValueError, "occurrence ID"):
                        seal(9, 10, TESTS, training)
                    with self.assertRaisesRegex(ValueError, "occurrence ID"):
                        misses(valid._replace(training=training), FULL, LEDGER)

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

    def test_scoring_rejects_changed_sealed_choices(self):
        decision = seal(9, 10, TESTS, TRAINING)
        parser, writer = decision.choices
        for choices in (
            (parser,),
            (parser, writer, writer),
            (writer, parser),
            (parser, ("writer", True, writer[2])),
            (("parser", True, ("prior failure", 6, "tie-a")), writer),
        ):
            with self.subTest(choices=choices), self.assertRaises(ValueError):
                misses(decision._replace(choices=choices), FULL, LEDGER)

        # A clean row leaves the choices unchanged even if it leaks future data.
        for pr, available in ((8, 10), (8, 11), (9, 1)):
            training = (*TRAINING, Evidence(pr, "leak", available, "writer", False))
            with self.subTest(pr=pr, available=available), self.assertRaises(ValueError):
                misses(decision._replace(training=training), FULL, LEDGER)

        for rows in permutations(TRAINING):
            for tests in permutations(TESTS):
                reordered = decision._replace(inventory=tests, training=rows)
                self.assertEqual(misses(reordered, FULL, LEDGER), EXPECTED)

    def test_independent_oracle(self):
        decision = seal(9, 10, TESTS, TRAINING)
        for rows in permutations(FULL.rows):
            self.assertEqual(misses(decision, FULL._replace(rows=rows), LEDGER), EXPECTED)
        passing = tuple((occ, test, "pass") for occ, test, _ in FULL.rows)
        self.assertEqual(misses(decision, FULL._replace(rows=passing), LEDGER), ())
        self.assertEqual(decision, seal(9, 10, TESTS, TRAINING))

    def test_occurrence_ids_are_opaque_nonblank_strings(self):
        decision = seal(9, 10, TESTS, TRAINING)
        ledger = LEDGER._replace(occurrences=frozenset({
            ("01", "writer"), ("1", "writer"), ("row-8", "parser"),
        }))
        rows = (("01", "writer", "fail"), ("1", "writer", "pass"), FULL.rows[0])
        for order in permutations(rows):
            self.assertEqual(misses(decision, FULL._replace(rows=order), ledger),
                             ((9, "full-19", 2, "01", "writer"),))

        invalid = [(1, True), (True, 1)]
        for bad in ("", " \t", 1, True, 1.0, [], {}):
            invalid.extend(((bad, "01"), ("01", bad), (bad, bad)))
        for scheduled, observed in invalid:
            with self.subTest(scheduled=scheduled, observed=observed):
                entries = ((scheduled, "writer"), ("1", "writer"), ("row-8", "parser"))
                # Keep unhashable IDs in a tuple so validation reaches misses.
                if not isinstance(scheduled, (list, dict)):
                    entries = frozenset(entries)
                report = FULL._replace(rows=((observed, "writer", "fail"), *rows[1:]))
                with self.assertRaisesRegex(ValueError, "occurrence ID"):
                    misses(decision, report, LEDGER._replace(occurrences=entries))

    def test_reject_invalid_run_ids_even_without_misses(self):
        class RunId(str):
            pass

        decision = seal(9, 10, TESTS, TRAINING)
        passing = tuple((occ, test, "pass") for occ, test, _ in FULL.rows)
        pairs = ((None, None), ("", ""), (" \t", " \t"), (True, 1), (1, True),
                 (RunId(FULL.run), LEDGER.run), (FULL.run, RunId(LEDGER.run)))
        for rows in (FULL.rows, passing):
            for reported, sealed in pairs:
                with self.subTest(rows=rows, reported=reported, sealed=sealed):
                    with self.assertRaises(ValueError):
                        misses(decision, FULL._replace(rows=rows, run=reported),
                               LEDGER._replace(run=sealed))

    def test_run_ids_are_opaque_and_keep_original_failure(self):
        decision = seal(9, 10, TESTS, TRAINING)
        with self.assertRaises(ValueError):
            misses(decision, FULL._replace(run="01"), LEDGER._replace(run="1"))
        for run in ("01", "1", " 1 "):
            with self.subTest(run=run):
                self.assertEqual(misses(decision, FULL._replace(run=run), LEDGER._replace(run=run)),
                                 ((9, run, 2, "row-3", "writer"),))

    def test_reject_invalid_attempts_even_without_misses(self):
        decision = seal(9, 10, TESTS, TRAINING)
        passing = tuple((occ, test, "pass") for occ, test, _ in FULL.rows)
        for rows in (FULL.rows, passing):
            for invalid, valid in ((True, 1), (False, 1), (2.0, 2), (0, 1), (-1, 1)):
                for reported, sealed in ((invalid, valid), (valid, invalid), (invalid, invalid)):
                    with self.subTest(rows=rows, reported=reported, sealed=sealed):
                        with self.assertRaises(ValueError):
                            misses(decision, FULL._replace(rows=rows, attempt=reported),
                                   LEDGER._replace(attempt=sealed))

    def test_valid_attempt_keeps_both_failures_before_passing_retry(self):
        decision = seal(9, 10, TESTS, TRAINING)
        ledger = LEDGER._replace(occurrences=LEDGER.occurrences | {("row-5", "writer")})
        report = FULL._replace(rows=(FULL.rows[0], FULL.rows[1],
                                     ("row-5", "writer", "fail"), FULL.rows[2]))
        self.assertEqual(misses(decision, report, ledger), (
            (9, "full-19", 2, "row-3", "writer"),
            (9, "full-19", 2, "row-5", "writer"),
        ))

    def test_missing_original_with_passing_retry_is_incomplete(self):
        decision = seal(9, 10, TESTS, TRAINING)
        truncated = FULL._replace(rows=(FULL.rows[0], FULL.rows[2]))
        with self.assertRaisesRegex(ValueError, "incomplete"):
            misses(decision, truncated, LEDGER)
        self.assertEqual(misses(decision, FULL, LEDGER), EXPECTED)

    def test_ledger_scope_time_and_exact_occurrences(self):
        decision = seal(9, 10, TESTS, TRAINING)
        for ledger in (LEDGER._replace(pr=8), LEDGER._replace(run="full-20"),
                       LEDGER._replace(attempt=1), LEDGER._replace(sealed_at=11)):
            with self.subTest(ledger=ledger), self.assertRaises(ValueError):
                misses(decision, FULL, ledger)
        for row in (("row-9", "writer", "fail"), ("row-3", "parser", "fail")):
            report = FULL._replace(rows=(FULL.rows[0], row, FULL.rows[2]))
            with self.subTest(row=row), self.assertRaisesRegex(ValueError, "occurrence"):
                misses(decision, report, LEDGER)

    def test_reject_unusable_report(self):
        decision = seal(9, 10, TESTS, TRAINING)
        for report in (FULL._replace(pr=8), FULL._replace(started=10),
                       FULL._replace(started=9), FULL._replace(reported=10),
                       FULL._replace(rows=FULL.rows[1:]),
                       FULL._replace(rows=FULL.rows + (FULL.rows[1],))):
            with self.subTest(report=report), self.assertRaises(ValueError):
                misses(decision, report, LEDGER)
