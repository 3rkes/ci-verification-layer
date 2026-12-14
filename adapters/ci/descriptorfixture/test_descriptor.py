import unittest
from dataclasses import asdict

from descriptor import candidate_descriptor


def expected_identity():
    return {
        "repository": "fixture/example",
        "workflow_id": 71,
        "commit": "a" * 40,
        "run_id": 801,
        "attempt": 2,
    }


def producer_report(**changes):
    # Keep the fake producer independent of the expected identity.
    record = {
        "repository": "fixture/example",
        "workflow_id": 71,
        "commit": "a" * 40,
        "run_id": 801,
        "attempt": 2,
        "report_name": "junit.xml",
    }
    record.update(changes)
    return record


class DescriptorTests(unittest.TestCase):
    def match(self, records):
        return candidate_descriptor(expected_identity(), "junit.xml", records)

    def test_exact_report_is_candidate_metadata_only(self):
        candidate = self.match([
            producer_report(report_name="summary.txt", attempt=1),
            producer_report(),
        ])
        self.assertEqual(asdict(candidate), producer_report())

    def test_each_binding_is_independently_required(self):
        changes = {
            "repository": "fixture/another",
            "workflow_id": 72,
            "commit": "b" * 40,
            "run_id": 802,
            "attempt": 1,
        }
        for field, stale in changes.items():
            with self.subTest(field=field):
                self.assertIsNone(self.match([producer_report(**{field: stale})]))

    def test_missing_unknown_or_malformed_metadata_fails_closed(self):
        for field in producer_report():
            record = producer_report()
            del record[field]
            with self.subTest(missing=field):
                self.assertIsNone(self.match([producer_report(), record]))
        for changes in (
            {"completed": True},
            {"commit": "a" * 7},
            {"attempt": True},
            {"run_id": "801"},
            {"workflow_id": 0},
            {"repository": None},
            {"report_name": []},
            {"report_name": ""},
        ):
            with self.subTest(changes=changes):
                self.assertIsNone(self.match([producer_report(**changes)]))

    def test_unknown_expected_identity_cannot_corroborate_unknown_metadata(self):
        expected = expected_identity()
        expected["commit"] = None
        self.assertIsNone(candidate_descriptor(
            expected, "junit.xml", [producer_report(commit=None)]
        ))

    def test_ambiguous_candidates_in_either_order(self):
        valid = producer_report()
        stale = producer_report(attempt=1)
        for records in ([valid, valid.copy()], [valid, stale], [stale, valid]):
            with self.subTest(records=records):
                self.assertIsNone(self.match(records))

    def test_absent_report_and_unapproved_names(self):
        self.assertIsNone(self.match([]))
        self.assertIsNone(self.match(None))
        for name in ("JUnit.xml", "nested/junit.xml", "../junit.xml", "other.xml"):
            records = [producer_report(report_name=name)]
            with self.subTest(name=name):
                self.assertIsNone(self.match(records))
                self.assertIsNone(candidate_descriptor(expected_identity(), name, records))

    def test_descriptor_count_boundary(self):
        unrelated = producer_report(report_name="other.xml")
        records = [unrelated] * 127 + [producer_report()]
        self.assertIsNotNone(self.match(records))
        self.assertIsNone(self.match(records + [unrelated]))

    def test_repository_length_boundary(self):
        for length in (140, 141):
            repository = "x/" + "r" * (length - 2)
            expected = expected_identity()
            expected["repository"] = repository
            with self.subTest(length=length):
                result = candidate_descriptor(
                    expected, "junit.xml", [producer_report(repository=repository)]
                )
                self.assertEqual(result is not None, length == 140)
        # An invalid producer record invalidates the list even under another name.
        self.assertIsNone(self.match([
            producer_report(),
            producer_report(repository="x/" + "r" * 139, report_name="other.xml"),
        ]))

    def test_report_name_length_boundary(self):
        for length in (128, 129):
            unrelated = producer_report(report_name="r" * length)
            with self.subTest(length=length):
                self.assertEqual(
                    self.match([unrelated, producer_report()]) is not None,
                    length == 128,
                )

    def test_numeric_boundaries(self):
        maximum = (1 << 63) - 1
        for field in ("workflow_id", "run_id", "attempt"):
            for value in (-1, 0, 1, maximum, maximum + 1):
                expected = expected_identity()
                expected[field] = value
                with self.subTest(field=field, value=value):
                    result = candidate_descriptor(
                        expected, "junit.xml", [producer_report(**{field: value})]
                    )
                    self.assertEqual(result is not None, value in (1, maximum))
            invalid = producer_report(report_name="other.xml", **{field: maximum + 1})
            with self.subTest(invalid_producer_field=field):
                self.assertIsNone(self.match([producer_report(), invalid]))


if __name__ == "__main__":
    unittest.main()
