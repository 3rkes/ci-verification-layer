import unittest
from dataclasses import replace

from cohort import Observation, partition


def observed(revision, instant):
    return Observation("synthetic/a", revision, "run-1", 1, "fail",
                       instant, instant, instant)


JAN = "2026-01-31T23:59:59Z"
FEB = "2026-02-01T00:00:00Z"
MAR = "2026-03-01T00:00:00Z"


class ChronologicalFixture(unittest.TestCase):
    def test_half_open_windows(self):
        for instant, expected in [
            ("2025-12-31T23:59:59Z", "held"),
            ("2026-01-01T00:00:00Z", "training"), (JAN, "training"),
            (FEB, "calibration"), (MAR, "evaluation"),
            ("2026-04-01T00:00:00Z", "held"),
        ]:
            with self.subTest(instant=instant):
                self.assertEqual(partition([observed("r", instant)]),
                                 {("synthetic/a", "r"): expected})

    def test_delayed_evidence(self):
        first = observed("r", JAN)
        for late in [replace(first, published=FEB, received=FEB),
                     replace(first, received=FEB)]:
            self.assertEqual(partition([first, late]), {("synthetic/a", "r"): "held"})

    def test_revision_groups_runs_and_retries_regardless_of_order(self):
        first = observed("r", JAN)
        other_repo = replace(first, repository="synthetic/b")
        other_revision = observed("s", MAR)
        for retry in [replace(observed("r", FEB), attempt=2, outcome="pass"),
                      replace(observed("r", FEB), run="run-2")]:
            rows = [first, retry, other_repo, other_revision]
            expected = {("synthetic/a", "r"): "held", ("synthetic/b", "r"): "training",
                        ("synthetic/a", "s"): "evaluation"}
            self.assertEqual(partition(rows), expected)
            self.assertEqual(partition(reversed(rows)), expected)

    def test_invalid_evidence_holds_valid_siblings(self):
        good = observed("r", JAN)
        for field in ("completed", "published", "received"):
            for invalid in (None, "", "2026-01-20", "2026-01-20T09:00:00",
                            "2026-02-30T00:00:00Z"):
                with self.subTest(field=field, invalid=invalid):
                    bad = replace(good, **{field: invalid})
                    self.assertEqual(partition([good, bad]), {("synthetic/a", "r"): "held"})
        early = replace(good, received="2026-01-01T00:00:00Z")
        self.assertEqual(partition([early]), {("synthetic/a", "r"): "held"})
