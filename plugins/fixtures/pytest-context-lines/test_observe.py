import unittest

from observe import observe


class ContextLinesTest(unittest.TestCase):
    def test_context_lines(self):
        shared = observe({
            "one.py": {1: ["alpha|run", "beta|run"]},
            "two.py": {3: ["alpha|setup", "beta|teardown", ""]},
        }, 1)
        self.assertEqual(shared, {
            "exit_status": 1,
            "attribution": "complete",
            "hits": {"A": ["F1"], "B": ["F1"]},
        })

        measured = observe({"two.py": {4: ["alpha|run"], 5: ["alpha|run"]}}, 0)
        self.assertEqual(measured, {
            "exit_status": 0,
            "attribution": "complete",
            "hits": {"A": ["F2"], "B": []},
        })
        self.assertEqual(observe(None, 1), {
            "exit_status": 1,
            "attribution": "unknown",
            "hits": {"A": [], "B": []},
        })

        for ambiguous in (
            {"two.py": {4: ["alpha|run", "beta-extra|run"]}},
            {"two.py": {4: ["alpha|run"]}, "other.py": {5: ["beta|run"]}},
        ):
            with self.subTest():
                self.assertEqual(observe(ambiguous, 2), {
                    "exit_status": 2,
                    "attribution": "unknown",
                    "hits": {"A": ["F2"], "B": []},
                })
