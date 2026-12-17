import unittest

from survey import survey


class SurveyTest(unittest.TestCase):
    def collect(self, artifacts):
        pulls = [{"number": 12, "head": {"sha": "c" * 40}, "base": {"sha": "b" * 40}}]
        responses = iter([pulls, {"artifacts": artifacts}])
        return survey("pytest-dev/pytest", "Python", lambda url: next(responses), lambda url: 401)

    def test_matched_report_metadata_is_ineligible(self):
        artifact = dict(id=10, expired=False, name="junit", workflow_run={"head_sha": "c" * 40})
        row = self.collect([artifact])
        self.assertEqual(row["surveyed"], 1)
        self.assertEqual(row["pr_range"], [12, 12])
        self.assertEqual(row["head_matched_entries"], 1)
        self.assertEqual(row["sample_archive_http_status"], 401)
        self.assertEqual(row["eligible"], 0)

    def test_expired_or_unlinked_reports_do_not_qualify(self):
        row = self.collect([dict(expired=True, name="junit", workflow_run={"head_sha": "c" * 40}),
                            dict(expired=False, name="junit", workflow_run=None)])
        self.assertEqual(row["report_name_candidates"], 0)
        self.assertNotIn("sample_archive_http_status", row)
        self.assertEqual(row["eligible"], 0)
