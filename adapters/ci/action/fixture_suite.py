"""Ordinary two-test suite for the offline workflow example."""
import os
import unittest


class Fixture(unittest.TestCase):
    def test_selected(self):
        self.assertEqual(2 + 2, 4)

    def test_omitted(self):
        self.assertEqual(os.environ.get("FIXTURE_RESULT", "pass"), "pass")


if __name__ == "__main__":
    unittest.main(verbosity=2)
