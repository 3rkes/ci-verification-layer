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

    def test_miss_accounting(self):
        decision = example("selection")
        failed = example("event")
        observations = {}
        misses = {}
        skipped = {item["test_id"] for item in decision["skipped"]}
        later_fail = {**failed, "test_attempt": 3}
        for event in (failed, deepcopy(failed), {**failed, "test_attempt": 2, "result": "passed"},
                      later_fail, {**failed, "run_attempt_id": "attempt-2"},
                      {**failed, "test_id": decision["selected"][0]["test_id"]}):
            EVENT.validate(event)
            key = tuple(event[k] for k in IDENTITY)
            self.assertEqual(observations.setdefault(key, event), event)
            if event["result"] in ("failed", "error") and event["test_id"] in skipped:
                record = {**example("miss-pending"), **{k: event[k] for k in IDENTITY}}
                MISS.validate(record)
                misses.setdefault((decision["decision_id"], key), record)
        self.assertEqual(len(misses), 3)
        self.assertEqual(len({(m["repo"], m["pr"]) for m in misses.values()}), 1)
        attributed = example("miss-attributed")
        original = misses[(decision["decision_id"], tuple(failed[k] for k in IDENTITY))]
        self.assertEqual({**original, "attribution": attributed["attribution"]}, attributed)


if __name__ == "__main__":
    unittest.main()
