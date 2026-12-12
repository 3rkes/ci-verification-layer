"""In-memory storage fixture for already validated #37 messages. No service entrypoint."""

import json
import unittest

EVENT_KEY = ("repo", "head_sha", "runner", "run_id", "run_attempt_id", "test_id", "test_attempt")


def event_key(message):
    return tuple(message[field] for field in EVENT_KEY)


def retain(records, key, message):
    encoded = json.dumps(message, sort_keys=True)
    if key in records and records[key] != encoded:
        raise ValueError("conflicting delivery")
    records[key] = encoded


class DraftStore:
    def __init__(self):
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
        retain(self.events, event_key(observation), observation)

    def miss(self, message):
        # Caller supplies a validated full-run/PR association from trusted run metadata.
        key = event_key(message)
        decision_id = message["decision_id"]
        decision = json.loads(self.decisions[decision_id])
        event = json.loads(self.events[key])
        if any(decision[field] != message[field] for field in ("repo", "head_sha", "runner")):
            raise ValueError("decision binding mismatch")
        if (decision_id, message["test_id"]) not in self.skips or event["result"] not in ("failed", "error"):
            raise ValueError("expected an omitted failure")
        occurrence = (decision_id, key)
        retain(self.misses, occurrence, {k: v for k, v in message.items() if k != "attribution"})
        if message["attribution"]["status"] == "attributed":
            retain(self.attributions, occurrence, message["attribution"])

    def read_miss(self, occurrence):
        attribution = json.loads(self.attributions.get(occurrence, '{"status": "pending"}'))
        return dict(json.loads(self.misses[occurrence]), attribution=attribution)


class StorageFixture(unittest.TestCase):
    def setUp(self):
        self.store = DraftStore()
        binding = dict(repo="opaque:repo-A", head_sha="b" * 40, runner="pytest")
        self.event = dict(binding, version="test-events.v1", run_id="r",
                          run_attempt_id="a", test_id="t", test_attempt=1, result="failed",
                          observed_at="2026-11-01T10:00:00Z", duration_ms=15)
        self.response = dict(binding, version="selection.v1", base_sha="a" * 40,
                             inventory_id="i", kind="response", decision_id="d",
                             confidence=0.99, full_suite=False, selected=[],
                             skipped=[dict(test_id="t", reason=dict(rule="model_score", score=0.1)),
                                      dict(test_id="u", reason=dict(rule="outside_coverage_and_import_graph"))])
        self.store.decision(self.response)
        self.store.event(self.event)
        self.miss = {field: self.event[field] for field in EVENT_KEY}
        self.miss.update(version="miss.v1", decision_id="d", pr=17,
                         observed_at=self.event["observed_at"], attribution=dict(status="pending"))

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
