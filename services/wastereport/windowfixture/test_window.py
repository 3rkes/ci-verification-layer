"""Offline reference ledger for issue 112. All rows are invented for this fixture."""

import unittest
from datetime import datetime, timedelta, timezone


END = datetime(2026, 4, 1, tzinfo=timezone.utc)
# (run, attempt), completion instant, runner-minutes, attribution
FIRST = (("alpha", 1), "2026-03-01T19:00:00-05:00", 5, "unrelated")
ROWS = (
    (("before", 1), "2026-03-01T23:59:59Z", 11, "unrelated"),
    FIRST,
    FIRST,  # identical redelivery
    (("alpha", 2), "2026-03-02T00:10:00Z", 5, "unrelated"),
    (("unknown", 1), "2026-04-01T00:59:59+01:00", 7, None),
    (("end", 1), "2026-04-01T00:00:00Z", 13, None),
)


def ledger(rows, end):
    start = end - timedelta(days=30)
    seen = {}
    included = {}
    duplicates = 0
    for key, stamp, minutes, attribution in rows:
        evidence = (datetime.fromisoformat(stamp), minutes, attribution)
        if key in seen:
            if evidence != seen[key]:
                raise ValueError(f"conflicting attempt {key}")
            duplicates += 1
            continue
        seen[key] = evidence
        if start <= evidence[0] < end:
            included[key] = (minutes, attribution)
    return included, duplicates


class WindowFixture(unittest.TestCase):
    def test_utc_edges_and_redelivery(self):
        expected = {("alpha", 1): (5, "unrelated"), ("alpha", 2): (5, "unrelated"),
                    ("unknown", 1): (7, None)}
        for rows in (ROWS, reversed(ROWS)):
            self.assertEqual(ledger(rows, END), (expected, 1))

    def test_unassigned_minutes_reconcile(self):
        entries, _ = ledger(ROWS, END)
        totals = {}
        for minutes, attribution in entries.values():
            totals[attribution] = totals.get(attribution, 0) + minutes
        self.assertEqual(totals, {"unrelated": 10, None: 7})
        self.assertEqual(sum(totals.values()), 17)

    def test_conflicting_redelivery(self):
        with self.assertRaisesRegex(ValueError, "conflicting attempt"):
            ledger([FIRST, (*FIRST[:2], 6, FIRST[3])], END)


if __name__ == "__main__":
    unittest.main()
