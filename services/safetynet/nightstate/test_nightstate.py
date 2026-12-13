import json
from dataclasses import replace
from pathlib import Path
import unittest

from nightstate import Binding, Result, Snapshot, Status, Terminal, evaluate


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
            terminal_minutes = {"on-time": 60, "late": 75, "repeated": 30}
            inventory = frozenset({("alpha", 1), ("beta", 1), ("gamma", 1)})
            terminal = (Terminal(NIGHT, terminal_minutes[case["name"]], inventory)
                        if case["name"] in terminal_minutes else None)
            for minute, *expected in case["checks"]:
                with self.subTest(case=case["name"], minute=minute):
                    actual = evaluate(NIGHT, frozenset(config["suite"]), frozenset(config["selected"]),
                                      config["timeout_minutes"], minute, snapshots, terminal)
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
        inventory = frozenset({("alpha", 1), ("beta", 1), ("beta", 2), ("beta", 3)})
        terminal = Terminal(NIGHT, 75, inventory)
        self.assertEqual(evaluate(NIGHT, suite, frozenset(), 60, 75, snapshots, terminal),
                         Status("complete-late", 60, 0, 2, 0, 2))

    def test_conflicting_attempt_cannot_report_clean(self):
        first = Snapshot(NIGHT, 5, (Result("beta", 1, "fail"), Result("beta", 2, "pass")))
        conflict = Snapshot(NIGHT, 5, (Result("beta", 2, "fail"),))
        terminal = Terminal(NIGHT, 5, frozenset({("beta", 1), ("beta", 2)}))
        for rows in ((first, conflict), (conflict, first)):
            self.assertEqual(evaluate(NIGHT, frozenset({"beta"}), frozenset(), 60, 60,
                                      rows, terminal), Status("incomplete", 60, None, None, 0, 1))

    def test_all_ids_present_requires_exact_attempts_and_bound_terminal(self):
        suite = frozenset({"alpha", "beta"})
        terminal = Terminal(NIGHT, 50, frozenset({("alpha", 1), ("beta", 1), ("beta", 2)}))
        latest = Snapshot(NIGHT, 45, (Result("alpha", 1, "pass"), Result("beta", 2, "pass")))
        earlier = Snapshot(NIGHT, 65, (Result("beta", 1, "pass"),))
        rows = (earlier, latest, latest)

        def status(end, minute=65, observations=rows):
            return evaluate(NIGHT, suite, frozenset(), 60, minute, observations, end)

        incomplete = Status("incomplete", 60, None, None, 0, 0)
        self.assertEqual(status(terminal, 60), incomplete)
        self.assertEqual(status(None), incomplete)
        for field in ("revision", "run", "window"):
            foreign = replace(NIGHT, **{field: "other"})
            self.assertEqual(status(replace(terminal, binding=foreign)), incomplete)
            self.assertEqual(status(terminal, observations=(latest, replace(earlier, binding=foreign))),
                             incomplete)
        self.assertEqual(status(replace(terminal, attempts=terminal.attempts - {("beta", 1)})),
                         incomplete)
        self.assertEqual(status(terminal), Status("complete-late", 60, 0, 0, 0, 0))
