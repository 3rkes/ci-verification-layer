import unittest
from dataclasses import replace

from nightstate import Binding, Result, Snapshot, Status, Terminal, evaluate


NIGHT = Binding("a" * 40, "run-1", "night-1")
SUITE = frozenset({"skipped"})
FAILURE = Snapshot(NIGHT, 1, (Result("skipped", 1, "fail"),))
COMPLETE = Terminal(NIGHT, 2, frozenset({("skipped", 1)}))
INVALID = (True, 1.0, 1.5, 0, -1)


def evaluate_night(snapshots, terminal):
    return evaluate(NIGHT, SUITE, frozenset(), 5, 5, snapshots, terminal)


class AttemptTypeTests(unittest.TestCase):
    def test_invalid_bound_result_raises(self):
        for attempt in INVALID:
            with self.subTest(attempt=attempt), self.assertRaises(ValueError):
                bad = Result("skipped", attempt, "fail")
                evaluate_night((FAILURE, Snapshot(NIGHT, 2, (bad,))), COMPLETE)

    def test_invalid_terminal_leaves_counts_outstanding(self):
        for attempt in INVALID:
            with self.subTest(attempt=attempt):
                terminal = Terminal(NIGHT, 2, frozenset({("skipped", attempt)}))
                self.assertEqual(evaluate_night((FAILURE,), terminal),
                                 Status("incomplete", 5, None, None, 0, 1))

    def test_foreign_and_future_evidence_ignored(self):
        for binding, minute in ((replace(NIGHT, run="other"), 1), (NIGHT, 6)):
            with self.subTest(binding=binding, minute=minute):
                snapshot = Snapshot(binding, minute, (Result("skipped", True, "fail"),))
                terminal = Terminal(binding, minute, frozenset({("skipped", True)}))
                self.assertEqual(evaluate_night((snapshot,), terminal),
                                 Status("missing", 5, None, None, 0, 0))

    def test_reordered_repeated_retries_keep_both_misses(self):
        second = Snapshot(NIGHT, 2, (Result("skipped", 2, "fail"),))
        passed = Snapshot(NIGHT, 3, (Result("skipped", 3, "pass"),))
        terminal = Terminal(NIGHT, 4, frozenset(("skipped", i) for i in (1, 2, 3)))
        for snapshots in ((FAILURE, second, passed), (passed, second, FAILURE, second, FAILURE)):
            self.assertEqual(evaluate_night(snapshots, terminal),
                             Status("complete", None, 0, 2, 0, 2))
