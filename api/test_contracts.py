"""Executable consumer-contract examples. All clocks, inventories and events are local fixtures."""
import json
import unittest
from copy import deepcopy
from pathlib import Path

from jsonschema import Draft202012Validator, FormatChecker, ValidationError

ROOT = Path(__file__).resolve().parent


def load(path):
    return json.loads((ROOT / path).read_text())


def example(name):
    return load(f"examples/{name}.json")


def validator(name):
    schema = load(f"{name}.schema.json")
    Draft202012Validator.check_schema(schema)
    return Draft202012Validator(schema, format_checker=FormatChecker())


SELECTION = validator("selection.v1")
EVENT = validator("test-events.v1")
MISS = validator("miss.v1")
BINDING = ("repo", "base_sha", "head_sha", "runner", "inventory_id")
IDENTITY = ("repo", "head_sha", "runner", "run_id", "run_attempt_id", "test_id", "test_attempt")
SELECTOR = dict(pytest="pytest_nodeid", jest="jest_test", vitest="vitest_test", go="go_test")


def subset_or_full(request, receive, elapsed_ms, threshold):
    """None means full suite. receive() models a transport with the remaining deadline."""
    try:
        SELECTION.validate(request)
        response = receive()
        SELECTION.validate(response)
        if request["kind"] != "request" or response["kind"] != "response" or response["full_suite"]:
            return None
        if any(request[key] != response[key] for key in BINDING):
            return None
        if not 0 <= threshold <= response["confidence"]:
            return None
        selected = response["selected"]
        if not selected:
            return None
        if any(item["kind"] != SELECTOR[request["runner"]] for item in selected):
            return None
        ids = [item["test_id"] for item in selected + response["skipped"]]
        if len(ids) != len(set(ids)) or set(ids) != set(request["inventory"]):
            return None
        return selected if elapsed_ms() < 3000 else None
    except (ValidationError, KeyError, TypeError, ValueError, OSError):
        return None


class Contracts(unittest.TestCase):
    def test_selection(self):
        req, resp = example("request"), example("selection")

        def evaluate(response, elapsed=0):
            return subset_or_full(req, lambda: response, lambda: elapsed, 0.9)

        self.assertEqual(evaluate(resp, 2999), resp["selected"])
        for response in (example("full-suite"), {**resp, "version": "selection.v2"},
                         {**resp, "confidence": 0.8}, {**resp, "repo": "other"},
                         {**resp, "skipped": []}, {**resp, "selected": resp["selected"] * 2},
                         {**resp, "skipped": [dict(test_id=req["inventory"][1])]},
                         {**resp, "selected": [dict(kind="go_test", test_id=req["inventory"][0])]},
                         {**resp, "selected": [dict(kind="shell", test_id=req["inventory"][0])]},
                         {**resp, "selected": [dict(kind="pytest_nodeid", test_id=req["inventory"][1])]}):
            with self.subTest(response=response):
                self.assertIsNone(evaluate(response))
        self.assertIsNone(evaluate(resp, 3000))
        self.assertIsNone(evaluate(resp, 3001))
        for err in (TimeoutError(), ConnectionError(), ValueError("invalid JSON")):
            def failed():
                raise err
            self.assertIsNone(subset_or_full(req, failed, lambda: 0, 0.9))

    def test_all_skipped_runs_full_suite(self):
        request = example("request")
        response = example("selection")
        reason = response["skipped"][0]["reason"]
        response["selected"] = []
        response["skipped"] = [dict(test_id=test_id, reason=reason) for test_id in request["inventory"]]
        self.assertFalse(SELECTION.is_valid(response))
        self.assertIsNone(subset_or_full(request, lambda: response, lambda: 0, 0.9))

    def test_closed_shapes(self):
        for name, check in (("event", EVENT), ("request", SELECTION), ("selection", SELECTION),
                            ("full-suite", SELECTION), ("miss-pending", MISS), ("miss-attributed", MISS)):
            payload = example(name)
            check.validate(payload)
            for field in ("raw_source", "token", "logs"):
                self.assertFalse(check.is_valid({**payload, field: "synthetic"}))
        req = example("request")
        del req["changed_files"][0]["old_path"]
        self.assertFalse(SELECTION.is_valid(req))
        self.assertFalse(SELECTION.is_valid({**example("full-suite"), "skipped": example("selection")["skipped"]}))
        event = example("event")
        del event["coverage"]
        EVENT.validate(event)
        EVENT.validate({**event, "coverage": []})
        self.assertFalse(EVENT.is_valid({**event, "coverage": None}))

class IncompleteEvidence(ValueError):
    """The comparison cannot support a miss total."""


class MissComparison:
    """In-memory consumer example. Trusted links come from full-run metadata."""

    def __init__(self, trusted_runs):
        self.trusted_runs = trusted_runs
        self.observations = {}
        self.misses = {}
        self.incomplete = False

    def observe(self, decision, pr, event):
        EVENT.validate(event)
        run = (event["repo"], event["run_id"], event["run_attempt_id"])
        expected = (decision["decision_id"], pr, decision["head_sha"], decision["runner"])
        ids = {item["test_id"] for item in decision["selected"] + decision["skipped"]}
        if (self.trusted_runs.get(run) != expected
                or any(event[k] != decision[k] for k in ("repo", "head_sha", "runner"))
                or (not decision["full_suite"] and event["test_id"] not in ids)):
            self.incomplete = True
            raise IncompleteEvidence("unverified decision, PR, run or test binding")
        identity = tuple(event[k] for k in IDENTITY)
        if self.observations.setdefault(identity, deepcopy(event)) != event:
            self.incomplete = True
            raise IncompleteEvidence("conflicting observation")
        skipped = {item["test_id"] for item in decision["skipped"]}
        if event["result"] in ("failed", "error") and event["test_id"] in skipped:
            record = {k: event[k] for k in IDENTITY}
            record.update(version="miss.v1", observed_at=event["observed_at"], pr=pr,
                          decision_id=decision["decision_id"], attribution={"status": "pending"},
                          flaky_classification="unknown")
            MISS.validate(record)
            self.misses.setdefault((decision["decision_id"], identity), record)

    def count(self):
        if self.incomplete:
            raise IncompleteEvidence("incomplete comparison")
        return len(self.misses)


class MissContracts(unittest.TestCase):
    def setUp(self):
        self.event = example("event")
        self.decision = example("selection")
        # Independently supplied by the full-run scheduler.
        binding = ("decision-7", 17, "b" * 40, "pytest")
        self.runs = {("example/widgets", "run-11", attempt): binding
                     for attempt in ("attempt-1", "attempt-2")}
        self.comparison = MissComparison(self.runs)

    def observe(self, **changes):
        self.comparison.observe(self.decision, 17, {**self.event, **changes})

    def test_trusted_binding_required(self):
        for changes in ({"repo": "other/repo"}, {"head_sha": "c" * 40}, {"runner": "jest"},
                        {"run_id": "other"}, {"run_attempt_id": "unregistered"},
                        {"test_id": "undiscovered"}, {"decision_id": "other"}, {"pr": 18}):
            with self.subTest(changes=changes):
                comparison = MissComparison(self.runs)
                decision = {**self.decision, "decision_id": changes.get("decision_id", "decision-7")}
                event = {**self.event, **{k: v for k, v in changes.items() if k in IDENTITY}}
                with self.assertRaises(IncompleteEvidence):
                    comparison.observe(decision, changes.get("pr", 17), event)
                with self.assertRaises(IncompleteEvidence):
                    comparison.count()
                self.assertFalse(comparison.observations)

    def test_conflicting_duplicate_preserves_original(self):
        self.observe()
        with self.assertRaises(IncompleteEvidence):
            self.observe(result="passed")
        self.assertEqual(list(self.comparison.observations.values()), [self.event])
        self.assertEqual(list(self.comparison.misses.values()), [example("miss-pending")])
        with self.assertRaises(IncompleteEvidence):
            self.comparison.count()

    def test_omitted_error_counts(self):
        self.observe(result="error")
        self.assertEqual(self.comparison.count(), 1)

    def test_distinct_attempts_count_after_pass(self):
        self.observe()
        self.observe()
        self.observe(result="passed", test_attempt=2)
        self.observe(test_attempt=3)
        self.observe(run_attempt_id="attempt-2")
        self.observe(test_id=self.decision["selected"][0]["test_id"])
        self.assertEqual(self.comparison.count(), 3)
        self.assertEqual({(m["repo"], m["pr"]) for m in self.comparison.misses.values()},
                         {("example/widgets", 17)})

    def test_classification_and_attribution_preserve_occurrence(self):
        self.observe()
        key, record = next(iter(self.comparison.misses.items()))
        self.assertEqual(record, example("miss-pending"))
        self.assertFalse(MISS.is_valid({k: v for k, v in record.items() if k != "flaky_classification"}))
        self.assertFalse(MISS.is_valid({**record, "flaky_classification": "unspecified"}))
        for classification in ("unknown", "flaky", "non_flaky"):
            record["flaky_classification"] = classification
            MISS.validate(record)
            self.observe()
            self.assertEqual(self.comparison.count(), 1)
            self.assertEqual(self.comparison.misses[key], {**example("miss-pending"),
                                                           "flaky_classification": classification})
        record["attribution"] = example("miss-attributed")["attribution"]
        MISS.validate(record)
        self.observe()
        self.assertEqual(self.comparison.count(), 1)
        self.assertEqual(self.comparison.misses[key], {**example("miss-attributed"),
                                                       "flaky_classification": "non_flaky"})
        self.assertEqual(list(self.comparison.observations.values()), [self.event])


if __name__ == "__main__":
    unittest.main()
