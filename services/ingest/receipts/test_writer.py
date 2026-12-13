"""Regression tests using only repository-owned synthetic envelopes."""
from concurrent.futures import ThreadPoolExecutor
from contextlib import closing
import json
from pathlib import Path
import runpy
import sqlite3
import tempfile
from threading import Barrier
import unittest

from writer import CONTRACT, initialize, receive

fixtures = runpy.run_path(str(CONTRACT))
RUN, SCOPE = fixtures["RUN"], fixtures["SCOPE"]


class Receipts(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.path = Path(directory.name) / "receipts.db"
        with closing(sqlite3.connect(self.path)) as db:
            initialize(db)

    def send(self, row, scope=SCOPE, barrier=None):
        with closing(sqlite3.connect(self.path)) as db:
            if barrier:
                barrier.wait(timeout=10)
            return receive(db, json.dumps(row).encode(), scope)

    def rows(self):
        with closing(sqlite3.connect(self.path)) as db:
            return db.execute("SELECT * FROM receipts ORDER BY installation, repository").fetchall()

    def test_racing_identical_and_conflicting_writers(self):
        attempts = [1, 1, 2, 2]
        barrier = Barrier(len(attempts))
        with ThreadPoolExecutor(len(attempts)) as pool:
            futures = [pool.submit(self.send, dict(RUN, attempt=a), SCOPE, barrier)
                       for a in attempts]
            outcomes = [f.result() for f in futures]
        self.assertCountEqual(outcomes, ["accepted", "duplicate", "conflict", "conflict"])
        winner = attempts[outcomes.index("accepted")]
        (row,) = self.rows()
        self.assertEqual(json.loads(row[-1])[-1], winner)
        for attempt, outcome in zip(attempts, outcomes):
            self.assertEqual(attempt == winner, outcome != "conflict")

    def test_ack_lost_after_commit(self):
        def deliver():
            self.assertEqual(self.send(dict(RUN, raw_webhook="PRIVATE_FIXTURE",
                                           execution=True, coverage=1, misses=0)), "accepted")
            raise ConnectionError("ack lost")

        with self.assertRaisesRegex(ConnectionError, "ack lost"):
            deliver()
        expected = [(*SCOPE, RUN["delivery"], json.dumps(
            [1, "workflow_run", "completed", RUN["revision"], RUN["run"], RUN["attempt"]]))]
        self.assertEqual(self.rows(), expected)
        self.assertEqual(self.send(RUN), "duplicate")
        self.assertEqual(self.rows(), expected)
        self.assertNotIn(b"PRIVATE_FIXTURE", self.path.read_bytes())

    def test_authorization_and_scope_partitions(self):
        self.assertEqual(self.send(RUN), "accepted")
        for field in ("installation", "repository"):
            foreign = dict(RUN, **{field: 33}, attempt=4)
            self.assertEqual(self.send(foreign), "invalid")
            scope = ("github", foreign["installation"], foreign["repository"])
            self.assertEqual(self.send(foreign, scope), "accepted")
            self.assertEqual(self.send(foreign, scope), "duplicate")
        self.assertEqual(self.send(RUN), "duplicate")
        self.assertEqual(len(self.rows()), 3)


if __name__ == "__main__":
    unittest.main()
