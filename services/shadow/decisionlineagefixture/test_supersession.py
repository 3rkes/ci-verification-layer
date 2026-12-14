"""Synthetic same-PR decision histories. Run with python3 -IB test_supersession.py."""

import sys
import unittest
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "lineagefixture"))
from controls import Row, Scope, compare


class Ledger:
    def __init__(self):
        self.current = {}
        self.confirmed = {}
        self.complete = set()

    def supersede(self, pr, receipt, selected):
        self.current[pr] = (receipt, selected)
        self.complete.discard(pr)

    def deliver(self, pr, receipt, rows, complete=True):
        expected, selected = self.current[pr]
        if receipt != expected:
            return
        misses = compare(expected, selected, rows, complete)
        if misses is not None:
            self.confirmed.setdefault((pr, receipt), set()).update(misses)
            self.complete.add(pr)


class SupersessionTest(unittest.TestCase):
    pr = ("fixture/repo", 17)
    old = Scope(pr[0], "decision-a", "a" * 40, "run", 1)

    def setUp(self):
        self.ledger = Ledger()
        self.failure = Row(self.old, "test/example", 1, "failed")
        self.ledger.supersede(self.pr, self.old, set())
        self.ledger.deliver(self.pr, self.old, [self.failure])
        self.original = {(self.pr, self.old): {(self.old, self.failure.test, 1)}}
        self.assertEqual(self.ledger.confirmed, self.original)
        self.assertEqual(self.ledger.complete, {self.pr})

    def exercise_transition(self, current):
        ledger = self.ledger
        ledger.supersede(self.pr, current, set())
        fresh = Row(current, self.failure.test, 1, "failed")
        for receipt, rows, complete in [
            (self.old, [self.failure], True),
            (current, [fresh, self.failure], True),
            (current, [fresh], False),
            (current, None, True),
        ]:
            with self.subTest(receipt=receipt, rows=rows, complete=complete):
                ledger.deliver(self.pr, receipt, rows, complete)
                self.assertEqual(ledger.complete, set())
                self.assertEqual(ledger.confirmed, self.original)

        expected = {**self.original, (self.pr, current): {(current, fresh.test, 1)}}
        for receipt, rows in [(current, [fresh]), (self.old, [self.failure]),
                              (current, [fresh, fresh])]:
            ledger.deliver(self.pr, receipt, rows)
            self.assertEqual(ledger.complete, {self.pr})
            self.assertEqual(ledger.confirmed, expected)

    def test_decision_changes_on_same_head(self):
        self.exercise_transition(self.old._replace(decision="decision-b"))

    def test_head_changes_with_same_decision_id(self):
        self.exercise_transition(self.old._replace(head="b" * 40))

    def test_new_head_and_decision(self):
        self.exercise_transition(self.old._replace(head="b" * 40, decision="decision-b"))


if __name__ == "__main__":
    unittest.main(verbosity=2)
