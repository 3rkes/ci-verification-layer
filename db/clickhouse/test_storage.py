"""Exercise the durable local entrypoint in the caller's disposable Compose project."""
from concurrent.futures import ThreadPoolExecutor
import json
from pathlib import Path
import subprocess
import sys
import unittest

from store import COMPOSE, store

PROJECT = sys.argv.pop(1)
HERE = Path(__file__).resolve().parent
COMPOSE_CMD = ["docker", "compose", "-p", PROJECT, "-f", str(COMPOSE)]


def sql(statement):
    command = COMPOSE_CMD + ["exec", "-T", "clickhouse", "clickhouse-client", "--multiquery"]
    return subprocess.check_output(command, input=statement, text=True).strip()


def migrate(direction):
    sql((HERE / f"001_events.{direction}.sql").read_text())


def example(name):
    return json.loads((HERE.parent / "prototype" / "examples" / f"{name}.json").read_text())


def rows(query):
    return [json.loads(line) for line in sql("USE verification_events; " + query
                                            + " FORMAT JSONEachRow").splitlines()]


class DurableStorage(unittest.TestCase):
    def rejected(self, message, reason, revision=None):
        command = [sys.executable, str(HERE / "store.py"), PROJECT]
        if revision is not None:
            command.extend(["--expected-revision", str(revision)])
        result = subprocess.run(command, input=json.dumps(message), text=True, capture_output=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("DB::Exception: " + reason, result.stderr)

    def test_migration_delivery_and_restart(self):
        migrate("up")
        event = example("event")
        decision = example("selection")
        pending = example("miss-pending")
        resolved = example("miss-attributed")
        decision["skipped"].append(dict(test_id="other", reason=dict(rule="model_score", score=0.01)))
        store(PROJECT, decision)
        store(PROJECT, decision)
        self.rejected(dict(decision, skipped=[]), "conflicting delivery")
        with ThreadPoolExecutor(max_workers=3) as pool:
            list(pool.map(lambda _: store(PROJECT, event), range(3)))
        self.rejected(dict(event, result="passed"), "conflicting delivery")
        unmeasured = dict(event, test_attempt=2, result="passed")
        del unmeasured["coverage"]
        retry = dict(event, run_attempt_id="retry", result="error", coverage=[])
        store(PROJECT, unmeasured)
        store(PROJECT, retry)
        store(PROJECT, pending)
        store(PROJECT, pending)
        self.rejected(dict(pending, pr=999), "conflicting miss")
        self.rejected(dict(pending, test_attempt=2), "missing omitted failure")
        self.rejected(dict(pending, decision_id="unknown"), "decision binding mismatch")
        store(PROJECT, dict(pending, run_attempt_id="retry"))
        store(PROJECT, resolved, 1)
        classified = dict(resolved, flaky_classification="flaky")
        store(PROJECT, classified, 2)
        store(PROJECT, resolved, 1)  # lost acknowledgement of an earlier revision
        store(PROJECT, pending)
        self.rejected(dict(resolved, flaky_classification="non_flaky"), "stale annotation revision", 1)
        store(PROJECT, event)
        migrate("up")
        subprocess.run(COMPOSE_CMD + ["up", "-d", "--force-recreate", "--wait", "clickhouse"], check=True)
        stored = rows("SELECT payload FROM test_events_v1")
        self.assertCountEqual([json.loads(row["payload"]) for row in stored], [event, unmeasured, retry])
        self.assertEqual(json.loads(rows("SELECT payload FROM decisions_v1")[0]["payload"]), decision)
        skips = rows("SELECT decision_id, test_id, reason FROM skipped_tests_v1")
        self.assertCountEqual([(r["decision_id"], r["test_id"], json.loads(r["reason"])) for r in skips],
                              [(decision["decision_id"], s["test_id"], s["reason"]) for s in decision["skipped"]])
        misses = rows("SELECT observation_json, attribution_json, classification FROM misses_v1")
        reconstructed = [dict(json.loads(m["observation_json"]), attribution=json.loads(m["attribution_json"]),
                              flaky_classification=m["classification"]) for m in misses]
        self.assertCountEqual(reconstructed, [classified, dict(pending, run_attempt_id="retry")])
        self.assertEqual(sql("SELECT count() FROM verification_events.miss_history_v1"), "4")
        migrate("down")
        migrate("down")
        self.assertEqual(sql("SHOW TABLES FROM verification_events"), "")
        migrate("up")
        store(PROJECT, event)
        self.assertEqual(json.loads(rows("SELECT payload FROM test_events_v1")[0]["payload"]), event)


if __name__ == "__main__":
    unittest.main()
