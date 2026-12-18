import unittest

from retry_context import observe_retries


class RetryContextTest(unittest.TestCase):
    def test_retry_context_ownership(self):
        failed = ("A", "failed", "alpha|run")
        sibling = ("B", "passed", "beta|run")
        shared = observe_retries([failed, ("A", "passed", "alpha|run"), sibling], {
            "one.py": {1: ["alpha|run", "beta|run"]},
            "two.py": {2: ["alpha|run", "beta|setup", "beta|teardown"]},
        })
        self.assertEqual(shared, {
            "executions": [
                {"case": "A", "outcome": "failed", "context": "alpha|run", "hits": []},
                {"case": "A", "outcome": "passed", "context": "alpha|run", "hits": []},
                {"case": "B", "outcome": "passed", "context": "beta|run", "hits": ["F1"]},
            ],
            "attribution": "unknown",
            "selection_misses": "unknown",
        })

        distinct = observe_retries([failed, ("A", "passed", "retry|run")], {
            "two.py": {2: ["retry|run", "alpha|setup"]},
            "one.py": {1: ["alpha|run", "retry|teardown"], 3: ["alpha|run"]},
        })
        self.assertEqual(distinct, {
            "executions": [
                {"case": "A", "outcome": "failed", "context": "alpha|run", "hits": ["F1"]},
                {"case": "A", "outcome": "passed", "context": "retry|run", "hits": ["F2"]},
            ],
            "attribution": "complete",
            "selection_misses": "unknown",
        })

    def test_missing_or_unrecognized_measurement(self):
        for measurement in (None, {"one.py": {1: ["other|run"]}},
                            {"other.py": {1: ["alpha|run"]}}):
            with self.subTest(measurement=measurement):
                result = observe_retries([("A", "failed", "alpha|run")], measurement)
                self.assertEqual(result["attribution"], "unknown")
                self.assertEqual(result["executions"][0]["hits"], [])
