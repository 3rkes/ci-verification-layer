"""In-memory storage fixture for validated v1 messages. No service entrypoint."""

import json
import unittest
from pathlib import Path

EVENT_KEY = ("repo", "head_sha", "runner", "run_id", "run_attempt_id", "test_id", "test_attempt")


def event_key(message):
    return tuple(message[field] for field in EVENT_KEY)


def retain(records, key, message):
    encoded = json.dumps(message, sort_keys=True)
    if key in records and records[key] != encoded:
        raise ValueError("conflicting delivery")
    records[key] = encoded


def example(name):
    return json.loads((Path(__file__).parent / "examples" / (name + ".json")).read_text())


class DraftStore:
    def __init__(self, trusted_runs):
        self.trusted_runs = trusted_runs
        self.incomplete = False
        self.classifications = {}
        self.events = {}
        self.decisions = {}
        self.skips = {}
        self.misses = {}
        self.attributions = {}

    def decision(self, response):
        decision_id = response["decision_id"]
        retain(self.decisions, decision_id, response)
        for skipped in response["skipped"]:
            retain(self.skips, (decision_id, skipped["test_id"]), skipped["reason"])

    def event(self, observation):
        try:
            retain(self.events, event_key(observation), observation)
        except ValueError:
            self.incomplete = True
            raise

    def miss(self, message):
        key = event_key(message)
        run = (message["repo"], message["run_id"], message["run_attempt_id"])
        decision_id = message["decision_id"]
        binding = (decision_id, message["pr"], message["head_sha"], message["runner"])
        if (self.trusted_runs.get(run) != binding or decision_id not in self.decisions
                or key not in self.events or (decision_id, message["test_id"]) not in self.skips):
            self.incomplete = True
            raise ValueError("unverified run, event or skipped test")
        decision = json.loads(self.decisions[decision_id])
        event = json.loads(self.events[key])
        if (any(decision[k] != message[k] for k in ("repo", "head_sha", "runner"))
                or event["observed_at"] != message["observed_at"]):
            self.incomplete = True
            raise ValueError("decision or observation mismatch")
        if event["result"] not in ("failed", "error"):
            raise ValueError("expected an omitted failure")
        occurrence = (decision_id, key)
        retain(self.misses, occurrence, {k: v for k, v in message.items() if k not in ("attribution", "flaky_classification")})
        if message["attribution"]["status"] == "attributed":
            retain(self.attributions, occurrence, message["attribution"])

        if message["flaky_classification"] != "unknown":
            self.classifications[occurrence] = message["flaky_classification"]

    def read_miss(self, occurrence):
        attribution = json.loads(self.attributions.get(occurrence, '{"status": "pending"}'))
        return dict(json.loads(self.misses[occurrence]), attribution=attribution,
                    flaky_classification=self.classifications.get(occurrence, "unknown"))


class StorageFixture(unittest.TestCase):
    def setUp(self):
        self.store = DraftStore({
            ("opaque:repo-A", "r", attempt): ("d", 17, "b" * 40, "pytest")
            for attempt in ("a", "retry")
        })
        binding = dict(repo="opaque:repo-A", head_sha="b" * 40, runner="pytest")
        self.event = dict(binding, version="test-events.v1", run_id="r",
                          run_attempt_id="a", test_id="t", test_attempt=1, result="failed",
                          observed_at="2026-11-01T10:00:00Z", duration_ms=15)
        self.response = dict(binding, version="selection.v1", base_sha="a" * 40,
                             inventory_id="i", kind="response", decision_id="d",
                             confidence=0.99, full_suite=False, selected=[dict(kind="pytest_nodeid", test_id="v")],
                             skipped=[dict(test_id="t", reason=dict(rule="model_score", score=0.1)),
                                      dict(test_id="u", reason=dict(rule="outside_coverage_and_import_graph"))])
        self.store.decision(self.response)
        self.store.event(self.event)
        self.miss = {field: self.event[field] for field in EVENT_KEY}
        self.miss.update(version="miss.v1", decision_id="d", pr=17,
                         observed_at=self.event["observed_at"], flaky_classification="unknown", attribution=dict(status="pending"))

    def test_merged_examples_and_annotations(self):
        store = DraftStore({("example/widgets", "run-11", "attempt-1"):
                            ("decision-7", 17, "b" * 40, "pytest")})
        event = example("event")
        pending = example("miss-pending")
        resolved = example("miss-attributed")
        occurrence = (pending["decision_id"], event_key(event))
        store.decision(example("selection"))
        store.event(event)
        store.miss(pending)
        self.assertEqual(store.read_miss(occurrence), pending)
        store.miss(dict(pending, flaky_classification="flaky"))
        store.miss(resolved)
        store.event(event)
        self.assertEqual(store.read_miss(occurrence), dict(resolved, flaky_classification="flaky"))
        store.miss(dict(pending, flaky_classification="non_flaky"))
        self.assertEqual(store.read_miss(occurrence), dict(resolved, flaky_classification="non_flaky"))
        self.assertEqual(len(store.misses), 1)

    def test_incomplete_evidence_preserves_misses(self):
        self.store.miss(self.miss)
        for change in (dict(pr=18), dict(run_attempt_id="unverified"), dict(test_id="unknown")):
            with self.subTest(change=change), self.assertRaises(ValueError):
                self.store.miss(dict(self.miss, **change))
        self.assertTrue(self.store.incomplete)
        self.assertEqual(self.store.read_miss(("d", event_key(self.miss))), self.miss)

    def test_event_identity(self):
        self.store.event(dict(self.event))
        with self.assertRaises(ValueError):
            self.store.event(dict(self.event, coverage=[]))
        self.assertEqual(json.loads(self.store.events[event_key(self.event)]), self.event)
        for field, value in zip(EVENT_KEY, ("other", "c" * 40, "jest", "r2", "a2", "u", 2)):
            changed = dict(self.event, coverage=[], **{field: value})
            self.store.event(changed)
            self.assertEqual(json.loads(self.store.events[event_key(changed)]), changed)
        self.assertEqual(len(self.store.events), 8)

    def test_immutable_reasons(self):
        self.store.decision(self.response)
        self.response["skipped"][0]["reason"]["score"] = 0.5
        with self.assertRaises(ValueError):
            self.store.decision(self.response)
        self.assertEqual(json.loads(self.store.skips["d", "t"]), dict(rule="model_score", score=0.1))
        self.assertEqual(json.loads(self.store.skips["d", "u"]), dict(rule="outside_coverage_and_import_graph"))

    def test_pending_and_attributed_replays(self):
        occurrence = ("d", event_key(self.miss))
        self.store.miss(self.miss)
        self.assertEqual(self.store.read_miss(occurrence), self.miss)
        resolved = dict(self.miss, attribution=dict(status="attributed", commit_sha="f" * 40))
        self.store.miss(resolved)
        self.store.miss(resolved)
        self.store.miss(self.miss)
        with self.assertRaises(ValueError):
            self.store.miss(dict(self.miss, pr=18))
        self.assertEqual(self.store.read_miss(occurrence), resolved)
        self.store.event(dict(self.event, test_attempt=2, result="passed"))
        with self.assertRaises(ValueError):
            self.store.miss(dict(self.miss, test_attempt=2))
        self.store.event(dict(self.event, run_attempt_id="retry", result="error"))
        self.store.miss(dict(self.miss, run_attempt_id="retry"))
        self.assertEqual(len(self.store.misses), 2)
        observations = map(json.loads, self.store.misses.values())
        self.assertEqual({(m["repo"], m["pr"]) for m in observations}, {("opaque:repo-A", 17)})


if __name__ == "__main__":
    unittest.main()
