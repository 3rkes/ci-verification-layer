"""Offline synthetic #20 -> #28 acceptance fixture. All jobs start together."""
import unittest
from dataclasses import dataclass, replace


@dataclass(frozen=True)
class Job:
    name: str
    sku: str
    # Each tuple contains (test ID, duration in seconds).
    tests: tuple

    @property
    def seconds(self):
        return sum(seconds for _, seconds in self.tests)


SHARDS = tuple(
    Job(f"shard-{i}", "synthetic-standard", (("keep", 61), ("omit", 58)))
    for i in range(1, 8)
)
CRITICAL = Job("critical", "synthetic-standard", (("always", 120),))
FULL = SHARDS + (CRITICAL,)
SELECTED = tuple(replace(job, tests=job.tests[:1]) for job in SHARDS) + (CRITICAL,)
NIGHTLY = (Job("nightly", "synthetic-standard", (("suite", 960),)),)


def metered_minutes(jobs):
    return sum((job.seconds + 59) // 60 for job in jobs)


@dataclass(frozen=True)
class Comparison:
    pr: int
    selected: tuple = SELECTED
    full: tuple = FULL
    complete: bool = True


def measured_work(comparison):
    """Require the expected job roster on both sides before counting a PR."""
    expected = {(job.name, job.sku) for job in FULL}
    for jobs in (comparison.full, comparison.selected):
        if len(jobs) != len(expected) or {(j.name, j.sku) for j in jobs} != expected:
            return None
    if not comparison.complete:
        return None
    selected_tests = {(j.name, test) for j in comparison.selected for test, _ in j.tests}
    return sum(seconds for j in comparison.full for test, seconds in j.tests
               if (j.name, test) not in selected_tests)


def summarize(comparisons):
    work_by_pr = {}
    for comparison in comparisons:
        work = measured_work(comparison)
        if work is not None:
            work_by_pr[comparison.pr] = work
    return len(work_by_pr), sum(work_by_pr.values())


class SyntheticMeterTest(unittest.TestCase):
    def test_parallel_jobs_and_meter(self):
        self.assertEqual([j.seconds for j in FULL], [119] * 7 + [120])
        self.assertEqual([j.seconds for j in SELECTED], [61] * 7 + [120])
        for jobs in (FULL, SELECTED):
            self.assertEqual(max(job.seconds for job in jobs), 120)
            self.assertEqual(metered_minutes(jobs), 16)
        self.assertEqual(measured_work(Comparison(1)), 406)

    def test_ten_prs_and_nightly(self):
        prs = [Comparison(n) for n in range(1, 11)]
        self.assertEqual(summarize(prs), (10, 4060))
        baseline = sum(metered_minutes(pr.full) for pr in prs)
        selected = sum(metered_minutes(pr.selected) for pr in prs)
        nightly = metered_minutes(NIGHTLY)
        self.assertEqual((baseline, selected, nightly), (160, 160, 16))
        for existing, expected_delta in ((False, 16), (True, 0)):
            with self.subTest(existing_nightly=existing):
                before = baseline + (nightly if existing else 0)
                after = selected + nightly
                self.assertEqual(after - before, expected_delta)

    def test_incomplete_comparisons(self):
        valid = Comparison(1)
        for incomplete in (
            Comparison(2, complete=False),
            Comparison(2, full=FULL[:-1]),
            Comparison(2, selected=SELECTED[:-1]),
            Comparison(2, selected=SELECTED[:-1] + (SELECTED[0],)),
            Comparison(2, selected=SELECTED[:-1] + (replace(CRITICAL, sku="other"),)),
        ):
            with self.subTest(incomplete=incomplete):
                self.assertIsNone(measured_work(incomplete))
                self.assertEqual(summarize([valid, valid, incomplete]), (1, 406))

    def test_complete_pr_with_no_omissions_counts(self):
        self.assertEqual(summarize([Comparison(1, selected=FULL)]), (1, 0))


if __name__ == "__main__":
    unittest.main()
