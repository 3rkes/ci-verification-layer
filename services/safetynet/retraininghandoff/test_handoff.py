import json
import sqlite3
import tempfile
import unittest
from contextlib import closing
from pathlib import Path

from handoff import Handoff, ObservationConflict


class LocalConsumer:
    def __init__(self, path):
        self.path = path

    def receive(self, key, miss):
        with closing(sqlite3.connect(self.path)) as db, db:
            db.execute("CREATE TABLE IF NOT EXISTS receipts (key TEXT PRIMARY KEY, miss TEXT)")
            db.execute("INSERT OR IGNORE INTO receipts VALUES (?, ?)", (key, json.dumps(miss)))
        return key

    def receipts(self):
        with closing(sqlite3.connect(self.path)) as db:
            return {key: json.loads(record) for key, record in db.execute("SELECT * FROM receipts")}


class HandoffTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.path = Path(directory.name) / "outbox.sqlite"
        self.consumer_path = self.path.with_name("consumer.sqlite")
        example = Path(__file__).resolve().parents[3] / "api/examples/miss-pending.json"
        self.miss = json.loads(example.read_text())

    def test_observation_conflicts_before_and_after_ack_across_reopen(self):
        sender = Handoff(self.path)
        key = sender.accept(self.miss)
        retry = dict(self.miss, test_attempt=2)
        retry_key = sender.accept(retry)
        self.assertNotEqual(key, retry_key)
        consumer = LocalConsumer(self.consumer_path)
        for acknowledged in (False, True):
            if acknowledged:
                self.assertTrue(Handoff(self.path).deliver(key, consumer.receive))
            for field, value in (("pr", 18), ("observed_at", "2026-11-01T10:01:00Z")):
                with self.subTest(acknowledged=acknowledged, field=field):
                    with self.assertRaisesRegex(ObservationConflict, field):
                        Handoff(self.path).accept(dict(self.miss, **{field: value}))
                    reopened = Handoff(self.path)
                    self.assertEqual(reopened.occurrence(key), self.miss)
                    self.assertEqual(reopened.occurrence(retry_key), retry)
                    self.assertEqual(reopened.pending(),
                                     [retry_key] if acknowledged else [key, retry_key])
                    if acknowledged:
                        self.assertFalse(reopened.deliver(key, lambda *_: self.fail("redelivery")))
                        self.assertEqual(consumer.receipts(), {key: self.miss})
                    else:
                        self.assertFalse(self.consumer_path.exists())
        self.assertTrue(Handoff(self.path).deliver(retry_key, consumer.receive))
        self.assertEqual(consumer.receipts(), {key: self.miss, retry_key: retry})
        self.assertEqual(Handoff(self.path).pending(), [])

    def test_attribution_redelivery_keeps_original_snapshot(self):
        example = Path(__file__).resolve().parents[3] / "api/examples/miss-attributed.json"
        attributed = json.loads(example.read_text())
        key = Handoff(self.path).accept(self.miss)
        consumer = LocalConsumer(self.consumer_path)
        for acknowledged in (False, True):
            if acknowledged:
                self.assertTrue(Handoff(self.path).deliver(key, consumer.receive))
            for snapshot in (self.miss, attributed):
                self.assertEqual(Handoff(self.path).accept(snapshot), key)
                reopened = Handoff(self.path)
                self.assertEqual(reopened.occurrence(key), self.miss)
                self.assertEqual(reopened.pending(), [] if acknowledged else [key])
        self.assertEqual(consumer.receipts(), {key: self.miss})

    def test_lost_ack_after_consumer_commit_and_restart(self):
        key = Handoff(self.path).accept(self.miss)
        sender = Handoff(self.path)
        self.assertEqual(sender.pending(), [key])

        def lose_ack(delivered_key, miss):
            LocalConsumer(self.consumer_path).receive(delivered_key, miss)
            raise ConnectionError("acknowledgment lost")

        with self.assertRaises(ConnectionError):
            sender.deliver(key, lose_ack)
        sender = Handoff(self.path)
        self.assertEqual(sender.pending(), [key])
        consumer = LocalConsumer(self.consumer_path)
        self.assertEqual(consumer.receipts(), {key: self.miss})
        self.assertTrue(sender.deliver(key, consumer.receive))
        self.assertEqual(consumer.receipts(), {key: self.miss})
        sender = Handoff(self.path)
        self.assertEqual(sender.accept(self.miss), key)
        self.assertEqual(sender.pending(), [])
        self.assertEqual(sender.occurrence(key), self.miss)
        self.assertFalse(sender.deliver(key, lambda *_: self.fail("unexpected redelivery")))

    def test_failed_attempts_then_pass_and_wrong_ack(self):
        sender = Handoff(self.path)
        confirmed = [dict(self.miss, test_attempt=i) for i in (1, 2)]
        first, second = [sender.accept(miss) for miss in confirmed]
        event = Path(__file__).resolve().parents[3] / "api/examples/event.json"
        passing_retry = dict(json.loads(event.read_text()), test_attempt=3, result="passed")
        with self.assertRaises(ValueError):
            sender.accept(passing_retry)
        self.assertEqual(sender.accept(confirmed[0]), first)
        self.assertFalse(sender.deliver(first, lambda *_: second))
        sender = Handoff(self.path)
        self.assertEqual(sender.pending(), [first, second])
        consumer = LocalConsumer(self.consumer_path)
        for key in sender.pending():
            self.assertTrue(sender.deliver(key, consumer.receive))
        self.assertEqual(consumer.receipts(), dict(zip((first, second), confirmed)))
        self.assertEqual(Handoff(self.path).pending(), [])
