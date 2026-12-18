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


# Expected identities come from the synthetic suite and selection decision,
# independently of either observed report. The final job is the critical job.
FULL_PLAN = (("keep", "omit"),) * 7 + (("always",),)
SELECTED_PLAN = (("keep",),) * 7 + (("always",),)
JOB_NAMES = tuple(f"shard-{i}" for i in range(1, 8)) + ("critical",)


def matches_plan(jobs, plan):
    expected = dict(zip(JOB_NAMES, plan))
    if len(jobs) != len(expected) or {job.name for job in jobs} != set(expected):
        return False
    for job in jobs:
        observed = []
        for entry in job.tests:
            if len(entry) != 2:
                return False
            test, seconds = entry
            if type(seconds) not in (int, float) or not 0 <= seconds < float("inf"):
                return False
            observed.append(test)
        if job.sku != "synthetic-standard" or sorted(observed) != sorted(expected[job.name]):
            return False
    return True


def metered_minutes(jobs):
    total = 0
    for job in jobs:
        minutes, remainder = divmod(job.seconds, 60)
        total += int(minutes) + (remainder > 0)
    return total


@dataclass(frozen=True)
class Comparison:
    pr: int
    selected: tuple = SELECTED
    full: tuple = FULL
    complete: bool = True
    selected_plan: tuple = SELECTED_PLAN


def measured_work(comparison):
    if not comparison.complete or not matches_plan(comparison.full, FULL_PLAN):
        return None
    if not matches_plan(comparison.selected, comparison.selected_plan):
        return None
    selected_tests = {(j.name, test) for j in comparison.selected for test, _ in j.tests}
    return sum(seconds for j in comparison.full for test, seconds in j.tests
               if (j.name, test) not in selected_tests)


def observed_baseline_minutes(comparisons):
    first_by_pr = {}
    minutes = {}
    for row in comparisons:
        if not matches_plan(row.full, FULL_PLAN):
            continue
        # Compare raw evidence independent of report order and selection.
        durations = {(job.name, test): seconds for job in row.full
                     for test, seconds in job.tests}
        if row.pr not in first_by_pr:
            first_by_pr[row.pr] = durations
            minutes[row.pr] = metered_minutes(row.full)
        elif first_by_pr[row.pr] != durations:
            # Keep the first report so retries cannot restore a conflict.
            minutes.pop(row.pr, None)
    return sum(minutes.values())


def summarize(comparisons):
    first_by_pr = {}
    verified = {}
    for comparison in comparisons:
        work = measured_work(comparison)
        if work is None:
            continue
        pr = comparison.pr
        # Equal totals can hide different selections. Keep the first report
        # even after a conflict so a later retry cannot restore the PR.
        if pr not in first_by_pr:
            first_by_pr[pr] = comparison
            verified[pr] = work
        elif first_by_pr[pr] != comparison:
            verified.pop(pr, None)
    return len(verified), sum(verified.values())


class SyntheticMeterTest(unittest.TestCase):
    def test_identical_complete_deliveries_count_once(self):
        deliveries = [Comparison(1), Comparison(1)]
        self.assertEqual(summarize(deliveries), (1, 7 * 58))
        self.assertEqual(observed_baseline_minutes(deliveries), 8 * 2)

    def test_conflicting_complete_deliveries_stay_excluded(self):
        partial = Comparison(1)
        all_tests = Comparison(1, selected=FULL, selected_plan=FULL_PLAN)
        other = Comparison(2, selected=FULL[:1] + SELECTED[1:],
                           selected_plan=FULL_PLAN[:1] + SELECTED_PLAN[1:])
        self.assertEqual(measured_work(partial), 7 * 58)
        self.assertEqual(measured_work(all_tests), 0)
        for first, second in ((partial, all_tests), (all_tests, partial)):
            for case, repeats in enumerate(([], [first], [second], [first, second])):
                with self.subTest(full_first=first == all_tests, case=case):
                    deliveries = [first, second, *repeats]
                    self.assertEqual(summarize(deliveries), (0, 0))
                    self.assertEqual(summarize([other, *deliveries]), (1, 6 * 58))
                    self.assertEqual(observed_baseline_minutes([other, *deliveries]),
                                     2 * 8 * 2)

    def test_different_selections_with_equal_work_stay_excluded(self):
        # Each delivery retains both tests on a different shard.
        left = Comparison(1, selected=FULL[:1] + SELECTED[1:],
                          selected_plan=FULL_PLAN[:1] + SELECTED_PLAN[1:])
        right = Comparison(1, selected=SELECTED[:1] + FULL[1:2] + SELECTED[2:],
                           selected_plan=SELECTED_PLAN[:1] + FULL_PLAN[1:2] + SELECTED_PLAN[2:])
        other = Comparison(2)
        for first, second in ((left, right), (right, left)):
            with self.subTest(first_shard_full=first == left):
                self.assertEqual(summarize([first]), (1, 6 * 58))
                self.assertEqual(summarize([first, second]), (0, 0))
                deliveries = [first, other, second, first, second]
                self.assertEqual(summarize(deliveries), (1, 7 * 58))
                self.assertEqual(observed_baseline_minutes(deliveries), 2 * 8 * 2)

    def test_conflicting_full_reports_stay_out_of_baseline(self):
        original = Comparison(1)
        sibling = Comparison(2)
        # Include a changed test split with the same raw job total.
        for keep, omit, minutes in ((61, 60, 17), (61, 59, 16), (62, 57, 16)):
            shard = replace(FULL[0], tests=(("keep", keep), ("omit", omit)))
            changed = Comparison(1, full=(shard,) + FULL[1:])
            self.assertEqual(observed_baseline_minutes([changed, changed]), minutes)
            for first, second in ((original, changed), (changed, original)):
                with self.subTest(keep=keep, omit=omit, original_first=first == original):
                    self.assertEqual(observed_baseline_minutes([first, second]), 0)
                    for retry in (first, second):
                        rows = [first, sibling, second, retry]
                        self.assertEqual(observed_baseline_minutes(rows), 16)

    def test_metered_minute_boundaries(self):
        for seconds, minutes in ((0, 0), (0.25, 1), (59.75, 1),
                                 (60, 1), (60.25, 2), (120, 2)):
            with self.subTest(seconds=seconds):
                job = replace(CRITICAL, tests=(("always", seconds),))
                self.assertEqual(metered_minutes((job,)), minutes)

    def test_round_once_per_job_after_summing_tests(self):
        parallel = tuple(replace(job, tests=(("keep", 0.25),)) for job in SHARDS[:2])
        together = replace(SHARDS[0], tests=(("keep", 0.25), ("omit", 0.25)))
        self.assertEqual(metered_minutes(parallel), 2)
        self.assertEqual(metered_minutes((together,)), 1)

    def test_fractional_baseline_preserves_raw_omitted_seconds(self):
        shard = replace(FULL[0], tests=(("keep", 60), ("omit", 0.25)))
        selected = replace(shard, tests=shard.tests[:1])
        row = Comparison(1, full=(shard,) + FULL[1:], selected=(selected,) + SELECTED[1:])
        self.assertEqual(observed_baseline_minutes([row]), 8 * 2)
        self.assertEqual(measured_work(row), 6 * 58 + 0.25)

    def test_parallel_jobs_and_meter(self):
        self.assertEqual([j.seconds for j in FULL], [119] * 7 + [120])
        self.assertEqual([j.seconds for j in SELECTED], [61] * 7 + [120])
        for jobs in (FULL, SELECTED):
            self.assertEqual(max(job.seconds for job in jobs), 120)
            self.assertEqual(metered_minutes(jobs), 16)
        self.assertEqual(measured_work(Comparison(1)), 406)

        zero_full = tuple(replace(job, tests=(("keep", 61), ("omit", 0.0)))
                          for job in SHARDS) + (CRITICAL,)
        zero = Comparison(1, full=zero_full)
        self.assertEqual(measured_work(zero), 0)
        self.assertEqual(summarize([zero]), (1, 0))
        self.assertEqual(observed_baseline_minutes([zero]), 16)

    def test_ten_prs_and_nightly(self):
        prs = [Comparison(n) for n in range(1, 11)]
        self.assertEqual(summarize(prs), (10, 4060))
        baseline = observed_baseline_minutes(prs)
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

        for side, jobs in (("full", FULL), ("selected", SELECTED)):
            first = jobs[0]
            name = first.tests[-1][0]
            for duration in ((-1,), (True,), (False,), (), (None,), ("1",),
                             (float("nan"),), (float("inf"),), (float("-inf"),)):
                with self.subTest(side=side, duration=duration):
                    tests = first.tests[:-1] + ((name, *duration),)
                    report = (replace(first, tests=tests),) + jobs[1:]
                    bad = Comparison(2, **{side: report})
                    baseline = 16 if side == "selected" else 0
                    self.assertIsNone(measured_work(bad))
                    self.assertEqual(summarize([bad]), (0, 0))
                    self.assertEqual(observed_baseline_minutes([bad]), baseline)
                    for rows in ([bad, valid], [valid, bad]):
                        self.assertEqual(summarize(rows), (1, 406))
                        self.assertEqual(observed_baseline_minutes(rows), baseline + 16)

    def test_missing_keep_with_job_present(self):
        missing = replace(SELECTED[0], tests=())
        incomplete = Comparison(2, selected=(missing,) + SELECTED[1:])
        with self.subTest("omitted work unavailable"):
            self.assertIsNone(measured_work(incomplete))
        with self.subTest("only complete comparisons count"):
            self.assertEqual(summarize([Comparison(1), incomplete]), (1, 406))

        self.assertEqual(observed_baseline_minutes([incomplete]), 16)
        self.assertEqual(observed_baseline_minutes([Comparison(1), incomplete]), 32)

    def test_full_report_missing_omit(self):
        incomplete = Comparison(1, full=(replace(FULL[0], tests=(("keep", 61),)),) + FULL[1:])
        self.assertIsNone(measured_work(incomplete))
        self.assertEqual(summarize([incomplete]), (0, 0))

    def test_complete_pr_with_no_omissions_counts(self):
        self.assertEqual(summarize([Comparison(1, selected=FULL, selected_plan=FULL_PLAN)]), (1, 0))


if __name__ == "__main__":
    unittest.main()
