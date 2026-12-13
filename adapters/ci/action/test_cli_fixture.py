"""Exercise the repository CLI and the existing local Action fixture together."""
import json
import os
from pathlib import Path
import runpy
import subprocess
import threading
import unittest
from http.server import BaseHTTPRequestHandler, HTTPServer

ACTION = Path(__file__).resolve().parent
ActionTest = runpy.run_path(str(ACTION / "test_entry.py"))["ActionTest"]


class CLIActionTest(ActionTest):
    def test_cli_handoff(self):
        binary = self.workspace / "ci-select"
        subprocess.run(
            ["go", "build", "-mod=readonly", "-o", str(binary), "."],
            cwd=ACTION.parents[2] / "cli",
            env=dict(os.environ, GOWORK="off", GOPROXY="off", GOTOOLCHAIN="local"),
            check=True,
        )

        # Give the synthetic PR a real change so the CLI reaches the endpoint.
        base = self.pr
        self.git("checkout", "-q", "--detach", base)
        (self.workspace / "changed.py").write_text("# synthetic fixture\n")
        self.git("add", "--", "changed.py")
        self.git("commit", "-qm", "fixture change")
        self.pr = self.git("rev-parse", "HEAD")
        diff = subprocess.check_output(
            ["git", "diff", "--no-ext-diff", "--no-renames", "--name-only", "-z",
             base, self.pr, "--"],
            cwd=self.workspace,
        )
        requests = []
        narrow = {
            "full_suite": False,
            "tests": ["fixture/selected"],
            "skip_reasons": {"fixture/omitted": "No changed coverage"},
        }

        class Handler(BaseHTTPRequestHandler):
            def do_POST(self):
                requests.append(json.loads(self.rfile.read(int(self.headers["Content-Length"]))))
                if self.path == "/unavailable":
                    self.send_error(503)
                    return
                if self.path != "/selection":
                    self.send_error(404)
                    return
                self.send_response(200)
                self.end_headers()
                self.wfile.write(json.dumps({**narrow, "confidence": 1}).encode())

            def log_message(self, *args):
                pass

        with HTTPServer(("127.0.0.1", 0), Handler) as server:
            worker = threading.Thread(target=server.serve_forever)
            worker.start()
            try:
                for route, expected in [("unavailable", {"full_suite": True}),
                                        ("selection", narrow)]:
                    with self.subTest(route=route):
                        result = subprocess.run(
                            [str(binary), "-api", f"http://127.0.0.1:{server.server_port}/{route}",
                             "-repo", "fixture/repo", "-base", base, "-head", self.pr,
                             "-runner", "pytest", "-min-confidence", "0.9"],
                            cwd=self.workspace, input=diff, capture_output=True,
                            check=True, timeout=6,
                        )
                        instruction = json.loads(result.stdout)
                        self.assertEqual(instruction, expected)
                        self.assertEqual(requests, [{
                            "repo": "fixture/repo", "base_sha": base, "head_sha": self.pr,
                            "changed_files": ["changed.py"], "runner": "pytest",
                        }])
                        requests.clear()

                        reports = []
                        if not instruction["full_suite"]:
                            # Deliver a report for the decision head while the
                            # ordinary job is testing a different checkout.
                            reports.append(self.report(self.pr))
                            self.git("checkout", "-q", "--detach", self.merge)
                        for status in (0, 1):
                            self.job(self.pr, json.dumps(reports), (False, 0),
                                     suite_status=status)
            finally:
                server.shutdown()
                worker.join()


if __name__ == "__main__":
    unittest.main()
