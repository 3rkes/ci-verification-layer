"""Offline outbox for already-confirmed, contract-valid miss.v1 snapshots."""

import json
import sqlite3
from contextlib import closing, contextmanager


IDENTITY = ("decision_id", "repo", "head_sha", "runner", "run_id",
            "run_attempt_id", "test_id", "test_attempt")


class ObservationConflict(ValueError):
    """A durable occurrence was redelivered with different observation facts."""


class Handoff:
    def __init__(self, path):
        self.path = path
        with self._transaction() as db:
            db.execute("""CREATE TABLE IF NOT EXISTS occurrences (
                occurrence_key TEXT PRIMARY KEY NOT NULL,
                record TEXT NOT NULL,
                acknowledged INTEGER NOT NULL DEFAULT 0)""")

    @contextmanager
    def _transaction(self):
        with closing(sqlite3.connect(self.path)) as db:
            db.execute("PRAGMA synchronous = FULL")
            with db:
                yield db

    def accept(self, miss):
        """Return the stable key once the original snapshot is durable."""
        if miss["version"] != "miss.v1":
            raise ValueError("expected a confirmed miss.v1")
        key = json.dumps([miss[field] for field in IDENTITY], separators=(",", ":"))
        record = json.dumps(miss, sort_keys=True)
        with self._transaction() as db:
            inserted = db.execute(
                """INSERT INTO occurrences (occurrence_key, record)
                   VALUES (?, ?) ON CONFLICT(occurrence_key) DO NOTHING""",
                (key, record))
            if inserted.rowcount == 0:
                stored, = db.execute(
                    "SELECT record FROM occurrences WHERE occurrence_key = ?",
                    (key,)).fetchone()
                original = json.loads(stored)
                for field in ("pr", "observed_at"):
                    if original[field] != miss[field]:
                        raise ObservationConflict(f"conflicting {field} for stored occurrence")
        return key

    def pending(self):
        with self._transaction() as db:
            return [row[0] for row in db.execute(
                "SELECT occurrence_key FROM occurrences WHERE acknowledged = 0 ORDER BY rowid")]

    def recovery(self, repo, decision_id):
        """Return (key, original snapshot, acknowledged) tuples in acceptance order."""
        with self._transaction() as db:
            rows = db.execute(
                """SELECT occurrence_key, record, acknowledged FROM occurrences
                   WHERE json_extract(record, '$.repo') = ?
                     AND json_extract(record, '$.decision_id') = ?
                   ORDER BY rowid""",
                (repo, decision_id))
            return [(key, json.loads(record), bool(ack)) for key, record, ack in rows]

    def occurrence(self, key):
        with self._transaction() as db:
            row = db.execute("SELECT record FROM occurrences WHERE occurrence_key = ?",
                             (key,)).fetchone()
        return json.loads(row[0]) if row else None

    def deliver(self, key, receive):
        """Callbacks may overlap. Only the delivery that acknowledges the row succeeds."""
        with self._transaction() as db:
            row = db.execute("""SELECT record FROM occurrences
                                WHERE occurrence_key = ? AND acknowledged = 0""",
                             (key,)).fetchone()
        if row is None:
            return False
        receipt = receive(key, json.loads(row[0]))
        if type(receipt) is not str or receipt != key:
            return False
        with self._transaction() as db:
            updated = db.execute(
                """UPDATE occurrences SET acknowledged = 1
                   WHERE occurrence_key = ? AND acknowledged = 0""",
                (key,))
            return updated.rowcount == 1
