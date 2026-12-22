import json
import unittest
from types import SimpleNamespace

from classify import Result, classify, tally


def call(outcome, **fields):
    return SimpleNamespace(when="call", outcome=outcome,
                           nodeid="NODE_SENTINEL", **fields)


CASES = (
    ("c01", call("skipped"), False, "skipped"),
    ("c02", call("skipped", wasxfail=""), True, "xfail"),
    ("c03", call("passed", wasxfail="REASON_SENTINEL"), True, "xpass"),
    ("c04", call("passed"), False, "passed"),
    ("c05", call("failed", longrepr="TRACE_SENTINEL"), False, "failed"),
    ("c06", call("failed", longrepr="[XPASS(strict)] REASON_SENTINEL"),
     False, "failed"),
    ("c07", call("unknown", wasxfail="REASON_SENTINEL"), True, "unresolved"),
)


class ClassificationTests(unittest.TestCase):
    def test_native_outcome_and_metadata(self):
        for alias, report, marked, category in CASES:
            with self.subTest(case=alias):
                expected = Result(report.outcome, marked)
                result = classify(report)
                self.assertEqual(result, expected)
                self.assertEqual(result.category, category)
                self.assertEqual(tally([report], 0)["counts"], {category: 1})

    def test_mixed_run(self):
        summary = tally((report for _, report, _, _ in CASES), native_exit=1)
        self.assertEqual(summary, {
            "native_exit": 1,
            "counts": {"skipped": 1, "xfail": 1, "xpass": 1,
                       "passed": 1, "failed": 2, "unresolved": 1},
        })
        self.assertEqual(sum(summary["counts"].values()), len(CASES))
        for sentinel in ("NODE_SENTINEL", "TRACE_SENTINEL", "REASON_SENTINEL"):
            self.assertNotIn(sentinel, json.dumps(summary))

    def test_independent_runs_and_repeated_inputs(self):
        report = call("passed", wasxfail="")
        self.assertEqual(tally([report, report], 0),
                         {"native_exit": 0, "counts": {"xpass": 2}})
        self.assertEqual(tally([], 5), {"native_exit": 5, "counts": {}})

    def test_three_phases_count_only_the_call(self):
        for alias, report, _, category in CASES:
            with self.subTest(case=alias):
                reports = [SimpleNamespace(when="setup", outcome="passed"),
                           report,
                           SimpleNamespace(when="teardown", outcome="passed")]
                self.assertEqual(tally(reports, 1),
                                 {"native_exit": 1, "counts": {category: 1}})

    def test_failed_setup_without_call(self):
        reports = [SimpleNamespace(when="setup", outcome="failed"),
                   SimpleNamespace(when="teardown", outcome="passed")]
        self.assertEqual(tally(reports, 1), {
            "native_exit": 1, "counts": {}, "unresolved_phases": {"setup": 1},
        })

    def test_failed_call_and_failed_teardown_are_both_retained(self):
        reports = [call("failed"), SimpleNamespace(
            when="teardown", outcome="failed", nodeid="NODE_SENTINEL",
            longrepr="TRACE_SENTINEL", wasxfail="REASON_SENTINEL")]
        self.assertEqual(tally(iter(reports), 1), {
            "native_exit": 1, "counts": {"failed": 1},
            "unresolved_phases": {"teardown": 1},
        })

    def test_unclear_phases_are_unresolved_without_private_details(self):
        reports = [SimpleNamespace(outcome="passed"),
                   SimpleNamespace(when="PRIVATE_PHASE", outcome="failed"),
                   SimpleNamespace(when="setup", outcome="unknown"),
                   SimpleNamespace(when="teardown")]
        self.assertEqual(tally(reports, 3), {
            "native_exit": 3, "counts": {},
            "unresolved_phases": {"unknown": 2, "setup": 1, "teardown": 1},
        })

    def test_missing_call_outcome_preserves_failures(self):
        for fields in ({}, {"wasxfail": "REASON_SENTINEL"}):
            with self.subTest(marked=bool(fields)):
                missing = SimpleNamespace(when="call", nodeid="NODE_SENTINEL",
                                          **fields)
                reports = [
                    missing, call("failed"), call("passed"), missing,
                    call("skipped"), call("skipped", wasxfail=""),
                    call("passed", wasxfail="REASON_SENTINEL"),
                    SimpleNamespace(when="teardown", outcome="failed"),
                ]
                summary = tally(iter(reports), native_exit=3)
                self.assertEqual(summary, {
                    "native_exit": 3,
                    "counts": {"unresolved": 2, "failed": 1, "passed": 1,
                               "skipped": 1, "xfail": 1, "xpass": 1},
                    "unresolved_phases": {"teardown": 1},
                })
                for sentinel in ("NODE_SENTINEL", "REASON_SENTINEL"):
                    self.assertNotIn(sentinel, json.dumps(summary))
