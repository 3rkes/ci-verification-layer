import json
import tempfile
import unittest
from pathlib import Path

from drain import drain
from handoff import Handoff
from test_handoff import LocalConsumer


class DrainTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.path = Path(directory.name) / "pending.sqlite"
        self.sender = Handoff(self.path)
        self.consumer = LocalConsumer(self.path.with_name("receipts.sqlite"))
        example = Path(__file__).resolve().parents[4] / "api/examples/miss-pending.json"
        miss = json.loads(example.read_text())
        self.records = [dict(miss, test_attempt=i) for i in (3, 1, 2)]
        self.keys = [self.sender.accept(record) for record in self.records]
        self.offers = []

    def receive(self, key, record):
        self.offers.append(key)
        return self.consumer.receive(key, record)

    def check_recovery(self, pending):
        sender = Handoff(self.path)
        self.assertEqual(sender.pending(), pending)
        self.offers.clear()
        drain(sender, self.receive, len(pending))
        self.assertEqual(self.offers, pending)
        self.assertEqual(sender.pending(), [])
        self.assertEqual(self.consumer.receipts(), dict(zip(self.keys, self.records)))

    def test_wrong_ack_consumes_budget_and_keeps_both_neighbors_isolated(self):
        first, second, third = self.keys

        def wrong_ack(key, record):
            receipt = self.receive(key, record)
            return third if key == first else receipt

        drain(self.sender, wrong_ack, 2)
        self.assertEqual(self.offers, [first, second])
        self.check_recovery([first, third])

    def test_interruption_after_receipt_preserves_tail_in_order(self):
        first, second, third = self.keys

        def interrupt(key, record):
            receipt = self.receive(key, record)
            if key == second:
                raise ConnectionError("simulated lost receipt")
            return receipt

        with self.assertRaises(ConnectionError):
            drain(self.sender, interrupt, 3)
        self.assertEqual(self.offers, [first, second])
        self.check_recovery([second, third])

    def test_zero_and_invalid_budgets_preserve_every_key(self):
        drain(self.sender, self.receive, 0)
        for budget in (-1, 1.5, True):
            with self.subTest(budget=budget), self.assertRaises(ValueError):
                drain(self.sender, self.receive, budget)
        self.assertEqual(self.offers, [])
        self.check_recovery(self.keys)
