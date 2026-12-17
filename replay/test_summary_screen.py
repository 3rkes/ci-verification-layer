import unittest

from summary_screen import signals


class SummaryScreenTest(unittest.TestCase):
    def test_aggregate_totals_do_not_identify_tests(self):
        hints = signals("2 passed in 3 seconds; coverage 98%")
        self.assertTrue(hints["outcome_hint"])
        self.assertFalse(hints["identity_hint"])
        self.assertFalse(hints["all_three"])

    def test_named_timed_failure_is_a_review_candidate(self):
        hints = signals("test_math.py::test_add failed in 35ms")
        self.assertTrue(hints["all_three"])
