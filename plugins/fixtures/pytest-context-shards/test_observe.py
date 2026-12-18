import unittest

from observe import Measurement, reconcile


class TestObserve(unittest.TestCase):
    def test_context_shards(self):
        expected = ("a", "b")
        shared = ("test_parse", 10)
        left = ("test_parse", 11)
        right = ("test_render", 10)
        a = ("a", [left, shared])
        b = ("b", [shared, right])
        foreign = ("other", [("test_foreign", 99)])

        both = frozenset({left, shared, right})
        first = frozenset({left, shared})
        cases = [
            ("complementary_and_shared", [a, b], both, True),
            ("reordered", [b, a], both, True),
            ("missing", [a], first, False),
            ("explicit_empty", [a, ("b", [])], first, True),
            ("duplicate_replaces_peer", [a, a], first, False),
            ("foreign_replaces_peer", [a, foreign], first, False),
            ("extra_foreign", [a, b, foreign], both, False),
        ]
        for name, arrivals, hits, complete in cases:
            with self.subTest(control=name):
                self.assertEqual(
                    reconcile(expected, arrivals), Measurement(hits, complete)
                )
