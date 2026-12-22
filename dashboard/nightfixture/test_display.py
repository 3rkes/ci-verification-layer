"""Check the visible cells in the standalone nightly evidence fixture."""
import unittest
from html.parser import HTMLParser
from pathlib import Path


class TableReader(HTMLParser):
    def __init__(self):
        super().__init__()
        self.rows = []
        self.cell = None

    def handle_starttag(self, tag, attrs):
        if tag == "tr":
            self.rows.append([])
        elif tag in ("th", "td"):
            self.cell = []

    def handle_data(self, data):
        if self.cell is not None:
            self.cell.append(data)

    def handle_endtag(self, tag):
        if tag in ("th", "td"):
            self.rows[-1].append("".join(self.cell).strip())
            self.cell = None


class TestNightDisplay(unittest.TestCase):
    def test_visible_evidence_and_counts(self):
        table = TableReader()
        table.feed(Path(__file__).with_name("index.html").read_text(encoding="utf-8"))
        table.close()
        self.assertEqual(table.rows, [
            ["Night (UTC)", "Evidence", "Misses"],
            ["2000-01-01", "Missing", "Unknown"],
            ["2000-01-02", "Late", "Unknown"],
            ["2000-01-03", "Incomplete", "Unknown"],
            ["2000-01-04", "Verified", "0"],
            ["2000-01-05", "Verified", "2"],
        ])


if __name__ == "__main__":
    unittest.main()
