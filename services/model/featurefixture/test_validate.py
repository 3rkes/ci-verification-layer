import unittest

from validate import validate


class FeatureFixtureTest(unittest.TestCase):
    def setUp(self):
        self.features = {
            "change_size": {"value": 0.25, "observed_at": 100},
            "files_touched": {"value": 1.0, "observed_at": 110},
            "recent_failure_rate": {"value": 0, "observed_at": 105},
        }

    def check(self):
        return validate(self.features, window_start=100, as_of=110)

    def test_complete_at_both_window_boundaries(self):
        self.assertEqual(self.check(), {})

    def test_absent_and_stale_are_reported_together(self):
        del self.features["change_size"]
        self.features["files_touched"]["observed_at"] = 99
        self.assertEqual(self.check(), {"change_size": "missing", "files_touched": "stale"})

    def test_invalid_values(self):
        for value, reason in (
            (None, "missing"), (False, "invalid type"), (True, "invalid type"),
            ("0", "invalid type"), (float("nan"), "non-finite"),
            (float("inf"), "non-finite"), (-float("inf"), "non-finite"),
            (-0.1, "outside normalized range"), (1.1, "outside normalized range"),
        ):
            with self.subTest(value=value):
                self.features["recent_failure_rate"]["value"] = value
                self.assertEqual(self.check(), {"recent_failure_rate": reason})

    def test_invalid_samples(self):
        for sample, reason in (
            (None, "missing"), (0, "invalid sample"), ({}, "missing"),
            ({"value": 0}, "invalid observation time"),
            ({"value": 0, "observed_at": False}, "invalid observation time"),
            ({"value": 0, "observed_at": 111}, "future"),
        ):
            with self.subTest(sample=sample):
                self.features["change_size"] = sample
                self.assertEqual(self.check(), {"change_size": reason})

    def test_invalid_context(self):
        for features, start, end in (([], 1, 2), ({}, 3, 2), ({}, False, 2), ({}, 1, None)):
            with self.subTest(features=features, start=start, end=end):
                with self.assertRaises(ValueError):
                    validate(features, window_start=start, as_of=end)
