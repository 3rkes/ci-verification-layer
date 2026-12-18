import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

ACTION = Path(__file__).resolve().parent


class ActionTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.workspace = Path(tmp.name)
        self.git("init", "-q", "-b", "base")
        suite = self.workspace / "adapters/ci/action/fixture_suite.py"
        suite.parent.mkdir(parents=True)
        suite.write_bytes((ACTION / "fixture_suite.py").read_bytes())
        self.git("add", "--", "adapters/ci/action/fixture_suite.py")
        self.git("commit", "-qm", "base")
        self.git("switch", "-qc", "pr")
        self.git("commit", "--allow-empty", "-qm", "pr")
        self.pr = self.git("rev-parse", "HEAD")
        self.git("switch", "-q", "base")
        self.git("commit", "--allow-empty", "-qm", "base advance")
        self.git("merge", "--no-ff", "-qm", "synthetic merge", "pr")
        self.merge = self.git("rev-parse", "HEAD")
        self.assertNotEqual(self.pr, self.merge)

    def git(self, *args):
        return subprocess.check_output(
            ["git", "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", *args],
            cwd=self.workspace, text=True).strip()

    def report(self, head):
        return {"head": head, "decision": "decision-1", "run": "fixture-run", "attempt": "1", "terminal_full": True,
                "events": [["fixture/selected", 1, "passed"], ["fixture/omitted", 1, "failed"]]}

    def job(self, head, reports, expected, *, path=None, suite_status=0, attempt_head=None,
            cli_case="", cli_result=None):
        output = self.workspace / "output"
        output.write_text("")
        env = dict(os.environ, GITHUB_WORKSPACE=str(self.workspace), GITHUB_OUTPUT=str(output),
                   EXPECTED_PR_HEAD=self.pr, ATTEMPT_HEAD=attempt_head or self.git("rev-parse", "HEAD"),
                   DECISION_ID="decision-1", RUN_ID="fixture-run", RUN_ATTEMPT="1",
                   FIXTURE_HEAD=head, FIXTURE_REPORTS=reports, GITHUB_ACTION_PATH=str(ACTION),
                   CLI_FIXTURE=cli_case,
                   PATH=path if path is not None else os.environ["PATH"])
        # Run the composite step followed by the ordinary suite, just as the example
        # workflow does. The two markers expose a silently narrowed or skipped suite.
        env["FIXTURE_RESULT"] = "fail" if suite_status else "pass"
        [action_command] = [line.strip()[5:] for line in (ACTION / "action.yml").read_text().splitlines()
                            if line.strip().startswith("run: ")]
        job = subprocess.run(["bash", "-c",
                              action_command + ' || true\n' +
                              'exec python3 -I adapters/ci/action/fixture_suite.py'],
                             cwd=self.workspace, env=env, capture_output=True, text=True,
                             timeout=140 if cli_case else 6)
        self.assertEqual(job.returncode, suite_status, job.stderr)
        self.assertIn("test_selected", job.stderr)
        self.assertIn("test_omitted", job.stderr)
        self.assertIn("Ran 2 tests", job.stderr)
        outputs = dict(line.split("=", 1) for line in output.read_text().splitlines())
        if cli_result is None:
            self.assertNotIn("cli_fixture_result", outputs)
        else:
            self.assertEqual(outputs.get("cli_fixture_result"), cli_result, job.stderr)
        self.assertEqual(json.loads(outputs["comparison"]),
                         dict(full_suite=True, comparison_complete=expected[0], observed_misses=expected[1]))

    def test_merge_binding_and_exit_parity(self):
        self.job(self.pr, json.dumps([self.report(self.pr)]), (False, 0), suite_status=1)
        self.job(self.pr, json.dumps([self.report(self.merge)]), (False, 0))
        self.job(self.merge, json.dumps([self.report(self.merge)]), (False, 0))
        self.assertEqual(self.git("rev-parse", "HEAD"), self.merge)

    def test_exact_pr_control_and_late_foreign_report(self):
        self.git("checkout", "-q", "--detach", self.pr)
        good = self.report(self.pr)
        self.job(self.pr, json.dumps([good]), (True, 1), suite_status=1)
        for field, foreign in [("head", self.merge), ("decision", "other"), ("run", "other"), ("attempt", "2")]:
            with self.subTest(field=field):
                bad = {**good, field: foreign, "events": [["fixture/omitted", 2, "failed"]]}
                self.job(self.pr, json.dumps([good, bad]), (False, 1), suite_status=1)
                self.job(self.pr, json.dumps([bad]), (False, 0))
        self.job(self.pr, json.dumps([good]), (False, 0), attempt_head=self.merge)
        self.job(self.merge, json.dumps([good]), (False, 0))

    def test_conflicting_delivery_preserves_observed_failure(self):
        self.git("checkout", "-q", "--detach", self.pr)
        failed = self.report(self.pr)
        passed = {**failed, "events": [["fixture/omitted", 1, "passed"]]}
        for deliveries in ([passed, failed, failed], [failed, failed, passed]):
            with self.subTest(first_outcome=deliveries[0]["events"][-1][-1]):
                self.job(self.pr, json.dumps(deliveries), (False, 1), suite_status=1)

    def test_error_missing_and_deadline(self):
        self.git("checkout", "-q", "--detach", self.pr)
        self.job(self.pr, "invalid", (False, 0))
        self.job(self.pr, "[]", (False, 0))
        fake = self.workspace / "git"
        fake.write_text("#!/bin/sh\nexec sleep 12\n")
        fake.chmod(0o755)
        self.job(self.pr, json.dumps([self.report(self.pr)]), (False, 0),
                 path=str(self.workspace) + ":" + os.environ["PATH"], suite_status=1)


if __name__ == "__main__":
    unittest.main()
