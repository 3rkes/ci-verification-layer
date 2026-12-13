"""Offline black-box fallback fixture. Run from any working directory."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer

CLI = Path(__file__).resolve().parents[1]
SELECTED = "synthetic_private_selected"
SKIPPED = "synthetic_private_skipped"
RESPONSE = json.dumps({"full_suite": False, "tests": [SELECTED],
                       "skip_reasons": {SKIPPED: "fixture"}, "confidence": 1}).encode()
OPTIONS = ["-q", "-o", "markers=synthetic full suite", "--", "tests/"]


def check(case, binary, recorder):
    received = threading.Event()
    release = threading.Event()

    class Handler(BaseHTTPRequestHandler):
        def log_message(self, *args):
            pass

        def do_POST(self):
            self.rfile.read(int(self.headers["Content-Length"]))
            self.send_response(200)
            self.end_headers()
            received.set()
            if case == "late":
                # Withhold the body until the CLI has independently returned.
                release.wait(12)
            try:
                self.wfile.write(RESPONSE[:-1] if case == "malformed" else RESPONSE)
            except (BrokenPipeError, ConnectionResetError):
                pass

    with HTTPServer(("127.0.0.1", 0), Handler) as server:
        thread = threading.Thread(target=server.handle_request, daemon=True)
        server.timeout = 10
        thread.start()
        try:
            result = subprocess.run([
                binary, "-api", f"http://127.0.0.1:{server.server_port}",
                "-repo", "fixture/example", "-base", "a"*40, "-head", "b"*40,
                "-runner", "pytest", "-min-confidence", "0.9",
            ], input=b"synthetic.py\0", capture_output=True, timeout=8)
        finally:
            release.set()
            thread.join()

    if not received.is_set() or result.returncode or result.stderr:
        raise RuntimeError(f"{case}: CLI request or process failed")
    if case == "timely":
        if json.loads(result.stdout).get("tests") != [SELECTED]:
            raise RuntimeError("timely control did not select the fixture test")
        return
    if result.stdout != b'{"full_suite":true}\n':
        raise RuntimeError(f"{case}: unexpected fallback output (redacted)")

    # Model the documented caller. The recorder stands in for its usual runner.
    command = [sys.executable, str(recorder), *OPTIONS]
    if not json.loads(result.stdout)["full_suite"]:
        command.extend(json.loads(result.stdout)["tests"])
    observed = subprocess.run(command, capture_output=True)
    if observed.returncode or observed.stderr or json.loads(observed.stdout) != [
        sys.executable, str(recorder), *OPTIONS
    ]:
        raise RuntimeError(f"{case}: full invocation changed (redacted)")


def main():
    with tempfile.TemporaryDirectory() as tmp:
        binary = Path(tmp) / "ci-select"
        recorder = Path(tmp) / "record.py"
        recorder.write_text("import json, sys\nprint(json.dumps([sys.executable, *sys.argv]))\n")
        subprocess.run(["go", "build", "-o", binary, "."], cwd=CLI, check=True,
                       env={**os.environ, "GOPROXY": "off", "GOTOOLCHAIN": "local",
                            "GOWORK": "off", "CGO_ENABLED": "0"})
        for case in ("timely", "malformed", "late"):
            check(case, binary, recorder)
            print(f"{case}: PASS")


if __name__ == "__main__":
    main()
