"""Offline counter checks for bounded, synthetic ingest outcomes."""
import unittest

# Logical delivery IDs and simulated ingest decisions in arrival order.
DELIVERIES = (
    ("fake-a", "accepted"),
    ("fake-b", "rejected"),
    ("fake-a", "accepted"),
    ("fake-c", "unknown"),
    ("fake-d", "accepted"),
    ("fake-c", "unknown"),
    ("fake-b", "rejected"),
)


def count_outcomes(deliveries):
    counts = dict.fromkeys(("accepted", "rejected", "unknown"), 0)
    seen = {}
    for identity, outcome in deliveries:
        if outcome not in counts:
            raise ValueError("unsupported fixture outcome")
        if identity in seen:
            if seen[identity] != outcome:
                raise ValueError("conflicting fixture outcomes")
            continue
        seen[identity] = outcome
        counts[outcome] += 1
    return len(seen), counts


class IngestCounters(unittest.TestCase):
    def test_every_prefix(self):
        # Expected (unique, accepted, rejected, unknown) after each delivery.
        expected = [(0, 0, 0, 0), (1, 1, 0, 0), (2, 1, 1, 0), (2, 1, 1, 0),
                    (3, 1, 1, 1), (4, 2, 1, 1), (4, 2, 1, 1), (4, 2, 1, 1)]
        self.assertEqual(len(expected), len(DELIVERIES) + 1)
        for size, (total, accepted, rejected, unknown) in enumerate(expected):
            with self.subTest(size=size):
                denominator, counts = count_outcomes(DELIVERIES[:size])
                self.assertEqual(denominator, total)
                self.assertEqual(counts, dict(accepted=accepted, rejected=rejected,
                                              unknown=unknown))
                self.assertEqual(sum(counts.values()), denominator)

    def test_replay(self):
        self.assertEqual(count_outcomes(DELIVERIES + DELIVERIES), count_outcomes(DELIVERIES))

    def test_conflict(self):
        with self.assertRaisesRegex(ValueError, "conflicting"):
            count_outcomes((("fake-a", "accepted"), ("fake-a", "rejected")))

    def test_unsupported_label(self):
        with self.assertRaisesRegex(ValueError, "unsupported"):
            count_outcomes((("fake-a", "other"),))


if __name__ == "__main__":
    unittest.main()
