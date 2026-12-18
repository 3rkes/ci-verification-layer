"""Exercise the manifest command with the repository-owned synthetic worktree."""
import json
from pathlib import Path
import runpy
import unittest

ACTION = Path(__file__).resolve().parent
ActionTest = runpy.run_path(str(ACTION / "test_entry.py"))["ActionTest"]


class CLIActionTest(ActionTest):
    def test_cli_handoff(self):
        self.git("checkout", "-q", "--detach", self.pr)
        (self.workspace / "changed.py").write_text("# synthetic fixture\n")
        self.git("add", "--", "changed.py")
        self.git("commit", "-qm", "fixture change")
        self.pr = self.git("rev-parse", "HEAD")
        report = json.dumps([self.report(self.pr)])

        for case, result in [
            ("matched", "observed_narrow_advisory"),
            ("unavailable", "observed_full_advisory"),
            ("deadline", "observed_full_advisory"),
            ("unknown", "unsupported"),
        ]:
            for status in (0, 1):
                with self.subTest(case=case, status=status):
                    self.job(self.pr, report, (True, 1), suite_status=status,
                             cli_case=case, cli_result=result)

        self.git("checkout", "-q", "--detach", self.merge)
        for status in (0, 1):
            with self.subTest(case="mismatched checkout", status=status):
                self.job(self.pr, report, (False, 0), suite_status=status,
                         cli_case="matched", cli_result="unbound")


if __name__ == "__main__":
    unittest.main()
