"""Offline acceptance examples for a synthetic configuration migration."""

import unittest


def apply_fixture(state):
    """Model a retryable backfill followed by a version marker update."""
    for row in state["repos"]:
        row.setdefault("mode", "shadow")
    state["version"] = 2


def expected_post():
    return {
        "version": 2,
        "repos": [
            {"id": "fixture-a", "mode": "shadow"},
            {"id": "fixture-b", "mode": "full"},
            {"id": "fixture-c", "mode": "shadow"},
        ],
    }


class RepeatabilityTests(unittest.TestCase):
    def assert_converges(self, state):
        for attempt in (1, 2):
            with self.subTest(attempt=attempt):
                apply_fixture(state)
                self.assertEqual(state, expected_post())

    def test_pre_state(self):
        self.assert_converges({
            "version": 1,
            "repos": [
                {"id": "fixture-a"},
                {"id": "fixture-b", "mode": "full"},
                {"id": "fixture-c"},
            ],
        })

    def test_interrupted_between_rows(self):
        self.assert_converges({
            "version": 1,
            "repos": [
                {"id": "fixture-a", "mode": "shadow"},
                {"id": "fixture-b", "mode": "full"},
                {"id": "fixture-c"},
            ],
        })

    def test_interrupted_before_version_update(self):
        state = expected_post()
        state["version"] = 1
        self.assert_converges(state)

    def test_already_complete(self):
        self.assert_converges(expected_post())
