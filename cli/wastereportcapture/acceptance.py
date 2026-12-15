import json
import re
import subprocess
import tempfile
import unittest
from pathlib import Path


class PinnedCapture(unittest.TestCase):
    def test_interrupted_replay(self):
        name = "TestInterruptedReplayCannotReusePriorCapture"
        result = subprocess.run(
            ["go", "test", "-count=1", "-v", "-run", f"^{name}$", "."],
            cwd=Path(__file__).resolve().parent, stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT, text=True, timeout=120,
        )
        self.assertEqual(result.returncode, 0, result.stdout)
        lines = result.stdout.splitlines()
        run = f"=== RUN   {name}"
        self.assertIn(run, lines, result.stdout)
        pattern = rf"--- PASS: {name} \([0-9]+(?:\.[0-9]+)?s\)"
        passed = [line for line in lines if re.fullmatch(pattern, line)]
        self.assertEqual(len(passed), 1, result.stdout)
        print(run, passed[0], sep="\n", flush=True)

    def test_real_cli_against_pinned_roster(self):
        with tempfile.TemporaryDirectory() as tmp:
            exe = Path(tmp) / "capture"
            subprocess.run(["go", "build", "-o", exe, "."], check=True)
            sentinel = "INERT_CAPTURE_TEST_SENTINEL"
            result = subprocess.run([exe], cwd=tmp, env={"GITHUB_TOKEN": sentinel},
                                    capture_output=True, check=True, text=True)
        self.assertNotIn(sentinel, result.stdout + result.stderr)
        data = json.loads(result.stdout)
        rows = data.pop("Executions")
        self.assertEqual(data, dict(Complete=False, Reason="invalid_interval",
                         ReaderCalls=4, FakeCalls=4, Deliveries=5, Timed=2, Priced=0,
                         ObservedSeconds=63, RetrySeconds=2, FullSeconds=None, ActualBill=None))
        expected = [(1, 1, 61, ""), (1, 2, None, ""),
                    (1, 3, None, "invalid_interval"), (2, 1, 2, "")]
        self.assertEqual([(r["Attempt"], r["Job"], r["Seconds"], r["DurationReason"])
                          for r in rows], expected)
        for r in rows:
            self.assertEqual((r["Repo"], r["Workflow"], r["Run"]), ("fixture/one", "wf", 1))
            self.assertEqual(r["Start"], "2026-11-01T00:00:00Z" if r["Attempt"] == 1
                             else "2026-11-30T23:59:59Z")


if __name__ == "__main__":
    unittest.main(verbosity=2)
