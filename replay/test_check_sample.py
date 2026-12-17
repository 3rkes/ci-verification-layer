import unittest

from check_sample import inspect


class CheckSampleTest(unittest.TestCase):
    def test_merge_report_with_unusual_name_is_probed_once(self):
        head, merge = "a" * 40, "b" * 40
        archive = dict(id=12, expired=False, name="matrix-2", workflow_run={"head_sha": merge})
        pages = iter([dict(head={"sha": head}, base={"sha": "c" * 40}, merge_commit_sha=merge),
                      dict(total_count=103, check_runs=[dict(output={"summary": "complete"})]),
                      dict(total_count=0, check_runs=[]),
                      dict(total_count=2, artifacts=[archive, archive])])
        probes = []
        def probe(url):
            probes.append(url)
            return 401
        row = inspect("pytest-dev/pytest", 123, lambda _: next(pages), probe)
        self.assertEqual(row["checks"][0]["listed"], 103)
        self.assertEqual(row["checks"][0]["inspected"], 1)
        self.assertEqual(len(probes), 1)
        self.assertEqual(row["archive_http_status"], 401)
        self.assertEqual(row["unexpired_matches"], 2)
        self.assertEqual(row["eligible"], 0)
