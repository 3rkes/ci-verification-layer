"""Offline page-budget fixture. From the repository root run:
python3 -B adapters/ci/pagefixture/test_page_budget.py -v

Synthetic evidence only. Exercises no production adapter, provider or selector.
"""

import unittest


class CannedCalls:
    def __init__(self, pages, cancel_at=None):
        self.pages = pages  # cursor -> (milliseconds until reply, next cursor)
        self.cancel_at = cancel_at
        self.now = 100
        self.calls = []

    def active(self, deadline):
        return self.now < deadline and (
            self.cancel_at is None or self.now < self.cancel_at
        )

    def fetch(self, cursor, deadline):
        self.calls.append((cursor, deadline))
        delay, successor = self.pages[cursor]
        end = min(self.now + delay, deadline)
        self.now = end if self.cancel_at is None else min(end, self.cancel_at)
        return successor


def collect(canned, deadline):
    """Return eligible evidence only after receiving the terminal reply."""
    cursor = "first"
    seen = set()
    while canned.active(deadline) and cursor not in seen:
        seen.add(cursor)
        try:
            cursor = canned.fetch(cursor, deadline)
        except KeyError:
            break
        if not canned.active(deadline):
            break
        if cursor is None:
            return "complete"
    return "full_suite"


class PageBudgetTests(unittest.TestCase):
    def test_original_deadline_reaches_every_call(self):
        calls = CannedCalls({"first": (900, "b"), "b": (900, "c"), "c": (1199, None)})
        deadline = calls.now + 3000
        self.assertEqual(collect(calls, deadline), "complete")
        self.assertEqual(calls.calls, [(c, deadline) for c in ("first", "b", "c")])

    def test_aggregate_expiry(self):
        for final_delay in (1500, 2000):
            with self.subTest(final_delay=final_delay):
                calls = CannedCalls({"first": (1500, "b"), "b": (final_delay, None)})
                self.assertEqual(collect(calls, 3100), "full_suite")
                self.assertEqual(calls.now, 3100)

    def test_cancellation(self):
        pages = {"first": (500, "b"), "b": (500, None)}
        for instant, count in [(100, 0), (350, 1), (600, 1), (850, 2), (1100, 2)]:
            with self.subTest(instant=instant):
                calls = CannedCalls(pages, cancel_at=instant)
                self.assertEqual(collect(calls, 3100), "full_suite")
                self.assertEqual(len(calls.calls), count)
                self.assertEqual(calls.now, instant)

    def test_missing_final_page_after_partial_fetch(self):
        calls = CannedCalls({"first": (5, "b"), "b": (5, "c")})
        self.assertEqual(collect(calls, 3100), "full_suite")
        self.assertEqual(calls.calls, [(c, 3100) for c in ("first", "b", "c")])


if __name__ == "__main__":
    unittest.main()
