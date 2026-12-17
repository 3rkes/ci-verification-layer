import csv
import sqlite3
import unittest
from pathlib import Path


FIXTURE = Path(__file__).resolve().parent
CASES = [
    "all-unpriced", "fractional-rates", "mixed", "no-rates",
    "untimed-only", "zero-only", "zero-rate",
]


class PartialPriceControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (FIXTURE / "expected.csv").open(newline="") as source:
            reader = csv.reader(source)
            header = next(reader)
            cls.expected = list(reader)

        db = sqlite3.connect(":memory:")
        try:
            cursor = db.execute((FIXTURE / "control.sql").read_text())
            cls.header = [column[0] for column in cursor.description]
            cls.actual = [
                ["unknown" if value is None else str(value) for value in row]
                for row in cursor
            ]
        finally:
            db.close()

        if cls.header != header:
            raise AssertionError(f"SQL columns {cls.header} differ from CSV {header}")
        for rows in (cls.expected, cls.actual):
            if sorted(row[0] for row in rows) != CASES:
                raise AssertionError(f"Expected one row per case, got {rows}")

    def check_case(self, label):
        expected = next(row for row in self.expected if row[0] == label)
        actual = next(row for row in self.actual if row[0] == label)
        self.assertEqual(actual, expected)

    def test_fractional_rates(self):
        self.check_case("fractional-rates")

    def test_mixed(self):
        self.check_case("mixed")

    def test_no_rates(self):
        self.check_case("no-rates")

    def test_untimed_only(self):
        self.check_case("untimed-only")

    def test_zero_only(self):
        self.check_case("zero-only")

    def test_zero_rate_prices_one_minute_at_zero_cents(self):
        self.check_case("zero-rate")

    def test_all_unpriced_keeps_same_time_with_unknown_subtotal(self):
        self.check_case("all-unpriced")
