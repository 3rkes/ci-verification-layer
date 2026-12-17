"""Fixed synthetic records, with no runner hooks or live inputs."""

import unittest

from observe import observe


def collector(alias, outcome):
    return dict(kind="CollectReport", alias=alias, outcome=outcome,
                nodeid="private/module.py", longrepr="private collection detail")


def case(alias, outcome, when="call"):
    return dict(kind="TestReport", alias=alias, outcome=outcome, when=when,
                nodeid="private/module.py::test_private", longrepr="private detail")


class CollectionTests(unittest.TestCase):
    def test_same_calls_after_different_collection_results(self):
        for outcome, status, complete in (
            ("passed", 0, None),
            ("failed", 1, False),
            ("skipped", 0, None),
        ):
            with self.subTest(outcome=outcome):
                reports = [
                    collector("c01", outcome),
                    collector("c02", "passed"),
                    case("t01", "passed"),
                    case("t02", "passed"),
                ]
                self.assertEqual(observe(reports, status), {
                    "collectors": {"c01": outcome, "c02": "passed"},
                    "cases": {"t01": "passed", "t02": "passed"},
                    "unknown_evidence": False,
                    "native_status": status,
                    "complete": complete,
                    "misses": None,
                })

    def test_collection_and_case_failures_survive_later_reports(self):
        reports = [
            collector("c01", "failed"),
            collector("c02", "passed"),
            case("t01", "passed", "setup"),
            case("t01", "failed"),
            case("t01", "passed", "teardown"),
            case("t02", "passed"),
        ]
        self.assertEqual(observe(reports, 1), {
            "collectors": {"c01": "failed", "c02": "passed"},
            "cases": {"t01": "failed", "t02": "passed"},
            "unknown_evidence": False,
            "native_status": 1,
            "complete": False,
            "misses": None,
        })

    def test_unknown_records_do_not_leak_or_erase_evidence(self):
        reports = [
            collector("c01", "passed"),
            case("t01", "failed"),
            case("t01", "passed"),
            collector("t02", "failed"),
            case("private/module.py::test_private", "failed"),
            case("t02", "unexpected"),
            case("t02", "passed", "setup"),
            None,
        ]
        self.assertEqual(observe(reports, 2), {
            "collectors": {"c01": "passed"},
            "cases": {"t01": "failed"},
            "unknown_evidence": True,
            "native_status": 2,
            "complete": None,
            "misses": None,
        })

    def test_no_case_evidence(self):
        for reports, expected in (
            ([], {}),
            ([collector("c01", "skipped")], {"c01": "skipped"}),
        ):
            self.assertEqual(observe(reports, 5), {
                "collectors": expected,
                "cases": {},
                "unknown_evidence": True,
                "native_status": 5,
                "complete": None,
                "misses": None,
            })
