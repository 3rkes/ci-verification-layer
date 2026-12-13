import unittest

from history import History, Outcome


class DeliveryTest(unittest.TestCase):
    def setUp(self):
        self.history = History()

    def test_duplicate_is_idempotent(self):
        self.assertEqual(self.history.deliver(1, Outcome.FAIL), "first")
        self.assertEqual(self.history.deliver(1, Outcome.FAIL), "duplicate")
        self.assertEqual(self.history.evidence(1), (Outcome.FAIL,))

    def test_distinct_retry_even_with_same_outcome_and_reversed_arrival(self):
        self.assertEqual(self.history.deliver(2, Outcome.FAIL), "retry")
        self.assertEqual(self.history.outcome(1), Outcome.UNKNOWN)
        self.assertEqual(self.history.deliver(1, Outcome.FAIL), "first")
        for attempt in (1, 2):
            self.assertEqual(self.history.evidence(attempt), (Outcome.FAIL,))

    def test_conflict_preserves_original_and_repeated_evidence(self):
        self.history.deliver(1, Outcome.FAIL)
        self.assertEqual(self.history.deliver(1, Outcome.PASS), "conflict")
        for outcome in (Outcome.PASS, Outcome.FAIL):
            self.assertEqual(self.history.deliver(1, outcome), "duplicate")
        self.assertEqual(self.history.evidence(1), (Outcome.FAIL, Outcome.PASS))
        self.assertEqual(self.history.outcome(1), Outcome.UNKNOWN)
        self.history.deliver(2, Outcome.PASS)
        self.assertEqual(self.history.outcome(2), Outcome.PASS)
        self.assertEqual(self.history.outcome(1), Outcome.UNKNOWN)

    def test_missing_and_explicit_unknown(self):
        self.assertEqual(self.history.evidence(1), ())
        self.assertEqual(self.history.outcome(1), Outcome.UNKNOWN)
        self.history.deliver(1, Outcome.UNKNOWN)
        self.assertEqual(self.history.evidence(1), (Outcome.UNKNOWN,))
        self.assertEqual(self.history.outcome(1), Outcome.UNKNOWN)

    def test_rejects_invalid_fields_without_echo_or_mutation(self):
        for attempt, outcome in ((True, Outcome.FAIL), (0, Outcome.PASS),
                                 ("fixture-invalid", Outcome.PASS), (1, "fixture-invalid")):
            with self.assertRaisesRegex(ValueError, "^expected a positive attempt and normalized outcome$"):
                self.history.deliver(attempt, outcome)
        self.assertEqual(self.history.evidence(1), ())


if __name__ == "__main__":
    unittest.main()
