import json
import sqlite3
import tempfile
import unittest
from contextlib import closing
from copy import deepcopy
from pathlib import Path
from unittest.mock import ANY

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

    def test_non_string_receipt_cannot_clear_pending_occurrence(self):
        class AlwaysEqual(str):
            def __eq__(self, other):
                return True

            def __ne__(self, other):
                return False

        scope = self.miss["repo"], self.miss["decision_id"]
        sibling = dict(self.miss, test_attempt=2)
        for name in ("any", "subclass"):
            with self.subTest(receipt=name):
                path = self.path.with_name(name + ".sqlite")
                sender = Handoff(path)
                key = sender.accept(self.miss)
                sibling_key = sender.accept(sibling)
                receipt = ANY if name == "any" else AlwaysEqual(sibling_key)
                self.assertIs(sender.deliver(key, lambda *_: receipt), False)

                reopened = Handoff(path)
                self.assertEqual(reopened.pending(), [key, sibling_key])
                self.assertEqual(reopened.recovery(*scope),
                                 [(key, self.miss, False), (sibling_key, sibling, False)])
                self.assertTrue(reopened.deliver(key, lambda offered, _: offered))
                self.assertFalse(reopened.deliver(key, lambda *_: self.fail("unexpected redelivery")))
                final = Handoff(path)
                self.assertEqual(final.pending(), [sibling_key])
                self.assertEqual(final.recovery(*scope),
                                 [(key, self.miss, True), (sibling_key, sibling, False)])

    def test_valid_inner_receipt_wins_single_acknowledgment(self):
        sender = Handoff(self.path)
        key = sender.accept(self.miss)
        sibling = dict(self.miss, test_attempt=2)
        sibling_key = sender.accept(sibling)
        consumer = LocalConsumer(self.consumer_path)

        def receive(offered, miss):
            self.assertTrue(Handoff(self.path).deliver(offered, consumer.receive))
            return consumer.receive(offered, miss)

        self.assertFalse(sender.deliver(key, receive))
        reopened = Handoff(self.path)
        self.assertEqual(reopened.pending(), [sibling_key])
        self.assertEqual(reopened.recovery(self.miss["repo"], self.miss["decision_id"]),
                         [(key, self.miss, True), (sibling_key, sibling, False)])
        self.assertFalse(reopened.deliver(key, lambda *_: self.fail("unexpected redelivery")))
        self.assertTrue(reopened.deliver(sibling_key, consumer.receive))
        self.assertEqual(consumer.receipts(), {key: self.miss, sibling_key: sibling})

    def test_wrong_inner_receipt_leaves_outer_delivery_eligible(self):
        sender = Handoff(self.path)
        key = sender.accept(self.miss)
        sibling_key = sender.accept(dict(self.miss, test_attempt=2))

        def receive(offered, miss):
            inner = Handoff(self.path)
            self.assertFalse(inner.deliver(offered, lambda *_: sibling_key))
            self.assertEqual(inner.pending(), [key, sibling_key])
            return offered

        self.assertTrue(sender.deliver(key, receive))
        self.assertEqual(Handoff(self.path).pending(), [sibling_key])

    def test_consumer_mutation_before_exception_preserves_redelivery(self):
        self._check_mutating_consumer(raises=True)

    def test_consumer_mutation_before_wrong_ack_preserves_redelivery(self):
        self._check_mutating_consumer(raises=False)

    def _check_mutating_consumer(self, *, raises):
        sender = Handoff(self.path)
        scope = self.miss["repo"], self.miss["decision_id"]
        retry = dict(self.miss, test_attempt=2)
        key = sender.accept(deepcopy(self.miss))
        retry_key = sender.accept(deepcopy(retry))
        self.assertNotEqual(key, retry_key)
        offered = []

        def mutate(delivered_key, miss):
            offered.append(delivered_key)
            self.assertEqual(miss, self.miss)
            miss["attribution"]["status"] = "changed"
            miss["test_attempt"] = 2
            if raises:
                raise ConnectionError("consumer offline")
            return retry_key

        if raises:
            with self.assertRaisesRegex(ConnectionError, "consumer offline"):
                sender.deliver(key, mutate)
        else:
            self.assertFalse(sender.deliver(key, mutate))
        self.assertEqual(offered, [key])

        reopened = Handoff(self.path)
        self.assertEqual(reopened.pending(), [key, retry_key])
        self.assertEqual(reopened.recovery(*scope),
                         [(key, self.miss, False), (retry_key, retry, False)])
        consumer = LocalConsumer(self.consumer_path)
        self.assertTrue(reopened.deliver(key, consumer.receive))
        self.assertEqual(consumer.receipts(), {key: self.miss})

        reopened = Handoff(self.path)
        self.assertEqual(reopened.pending(), [retry_key])
        self.assertEqual(reopened.recovery(*scope),
                         [(key, self.miss, True), (retry_key, retry, False)])
        self.assertFalse(reopened.deliver(key, lambda *_: self.fail("unexpected redelivery")))

    def test_recovery_preserves_acceptance_order_and_exact_scope(self):
        sender = Handoff(self.path)
        scope = self.miss["repo"], self.miss["decision_id"]
        retry = dict(self.miss, test_attempt=2)
        retry_key = sender.accept(retry)
        sender.accept(dict(self.miss, repo="example/other"))
        key = sender.accept(self.miss)
        sender.accept(dict(self.miss, decision_id="decision-8"))
        self.assertEqual(sender.accept(retry), retry_key)
        self.assertTrue(sender.deliver(key, LocalConsumer(self.consumer_path).receive))

        reopened = Handoff(self.path)
        self.assertEqual(reopened.recovery(*scope),
                         [(retry_key, retry, False), (key, self.miss, True)])
        self.assertEqual(reopened.recovery("example/other", "decision-8"), [])

    def test_recovery_tracks_only_successful_acknowledgments(self):
        sender = Handoff(self.path)
        scope = self.miss["repo"], self.miss["decision_id"]
        retry = dict(self.miss, test_attempt=2)
        key = sender.accept(self.miss)
        retry_key = sender.accept(retry)

        def unavailable(*_):
            raise ConnectionError("offline")

        self.assertFalse(sender.deliver(key, lambda *_: retry_key))
        with self.assertRaises(ConnectionError):
            sender.deliver(retry_key, unavailable)
        reopened = Handoff(self.path)
        self.assertEqual(reopened.recovery(*scope),
                         [(key, self.miss, False), (retry_key, retry, False)])
        self.assertEqual(reopened.pending(), [key, retry_key])
        consumer = LocalConsumer(self.consumer_path)
        self.assertTrue(reopened.deliver(retry_key, consumer.receive))
        reopened = Handoff(self.path)
        self.assertEqual(reopened.recovery(*scope),
                         [(key, self.miss, False), (retry_key, retry, True)])
        self.assertEqual(reopened.pending(), [key])
        self.assertEqual(consumer.receipts(), {retry_key: retry})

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
                    scope = self.miss["repo"], self.miss["decision_id"]
                    recovered = reopened.recovery(*scope)
                    expected = [(key, self.miss, acknowledged), (retry_key, retry, False)]
                    self.assertEqual(recovered, expected)
                    recovered[0][1]["attribution"]["status"] = "changed"
                    self.assertEqual(reopened.recovery(*scope), expected)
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
