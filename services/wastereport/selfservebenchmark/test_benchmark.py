import json
import unittest

from benchmark import fixture, run


class Acceptance(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.window, cls.pages = fixture()

    def result(self, pages, **kwargs):
        report, times = run(self.window, pages, **kwargs)
        self.assertEqual(times["end_to_end"], sum(times[k] for k in ("acquisition", "compute", "render")))
        self.assertTrue(all(v >= 0 for v in times.values()))
        return json.loads(report)

    def test_full_cohort(self):
        self.assertEqual([len(p) for p in self.pages], [80] * 30)
        starts = {row["started_at"][:10] for page in self.pages for row in page}
        self.assertEqual(sorted(starts), [f"2026-11-{day:02d}" for day in range(1, 31)])
        r = self.result(self.pages)
        self.assertEqual((r["coverage"], r["calls"]), ("complete", 30))
        self.assertEqual(r["acquired_distinct_jobs"], 1920)
        self.assertEqual(r["acquired_unmeasured_jobs"], 960)
        self.assertEqual(r["measured_subtotal_seconds"], 30240)
        self.assertIsNone(r["full_window_seconds"])

    def test_limits_and_partial(self):
        for pages, options, reason in [
            (self.pages, dict(max_calls=1), "call_limit"),
            (self.pages[:1], dict(truncated=True), "truncated"),
            (self.pages, dict(budget_ns=4, clock=iter(range(8)).__next__), "timeout"),
        ]:
            with self.subTest(reason=reason):
                r = self.result(pages, **options)
                self.assertEqual(r["coverage"], reason)
                self.assertEqual(r["measured_subtotal_seconds"], 1008)
                self.assertIsNone(r["full_window_seconds"])

    def test_empty_and_unknown(self):
        for pages, options, expected in [
            ([], {}, 0), ([], dict(truncated=True), None),
            (self.pages, dict(budget_ns=0), None)
        ]:
            r = self.result(pages, **options)
            self.assertEqual(r["measured_subtotal_seconds"], expected)
            self.assertEqual(r["full_window_seconds"], expected)
