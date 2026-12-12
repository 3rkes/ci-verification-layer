import json
from dataclasses import replace
from pathlib import Path
import unittest

from nightstate import Binding, Result, Snapshot, Status, evaluate


FIXTURE = Path(__file__).resolve().parents[1] / "testdata/nightly-observations/timelines.json"
NIGHT = Binding("a" * 40, "run-1", "night-1")


class NightStateTests(unittest.TestCase):
    def test_merged_checkpoints(self):
        config = json.loads(FIXTURE.read_text())
        for case in config["cases"]:
            snapshots = tuple(
                Snapshot(NIGHT, minute, tuple(Result(test, 1, outcome)
                         for test, outcome in results.items()))
                for minute, results in case["events"]
            )
            for minute, *expected in case["checks"]:
                with self.subTest(case=case["name"], minute=minute):
                    actual = evaluate(NIGHT, frozenset(config["suite"]), frozenset(config["selected"]),
                                      config["timeout_minutes"], minute, snapshots)
                    self.assertEqual(actual, Status(*expected))

    def test_each_binding_field_must_match(self):
        partial = Snapshot(NIGHT, 3, (Result("beta", 1, "fail"),))
        results = (Result("alpha", 1, "fail"), Result("beta", 2, "fail"))
        for field, value in (("revision", NIGHT.revision[:-1] + "b"),
                             ("run", "run-2"), ("window", "night-2")):
            with self.subTest(field=field):
                foreign = Snapshot(replace(NIGHT, **{field: value}), 4, results)
                for snapshots, expected in (
                    ((foreign,), Status("missing", 60, None, None, 0, 0)),
                    ((partial, foreign), Status("incomplete", 60, None, None, 0, 1)),
                ):
                    self.assertEqual(evaluate(NIGHT, frozenset({"alpha", "beta"}),
                                              frozenset({"alpha"}), 60, 90, snapshots), expected)

    def test_attempts_replays_and_disjoint_partials(self):
        suite = frozenset({"alpha", "beta"})
        first = Snapshot(NIGHT, 5, (Result("beta", 1, "fail"),))
        retry = Snapshot(NIGHT, 8, (Result("beta", 2, "fail"), Result("beta", 3, "pass")))
        other = Snapshot(NIGHT, 9, (Result("alpha", 1, "pass"),))
        full = Snapshot(NIGHT, 75, (Result("beta", 3, "pass"), Result("alpha", 1, "pass")))
        snapshots = (full, other, retry, replace(first, minute=10), first)
        self.assertEqual(evaluate(NIGHT, suite, frozenset(), 60, 60, snapshots),
                         Status("incomplete", 60, None, None, 0, 2))
        self.assertEqual(evaluate(NIGHT, suite, frozenset(), 60, 75, snapshots),
                         Status("complete-late", 60, 0, 2, 0, 2))

    def test_conflicting_attempt_cannot_report_clean(self):
        snapshots = tuple(Snapshot(NIGHT, 5, (Result("beta", 1, outcome),))
                          for outcome in ("pass", "fail"))
        with self.assertRaisesRegex(ValueError, "conflicting outcomes"):
            evaluate(NIGHT, frozenset({"beta"}), frozenset(), 60, 5, snapshots)
