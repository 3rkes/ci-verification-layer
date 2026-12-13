"""Run the repository CLI against one fixed, local synthetic service."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer

ACTION = Path(__file__).resolve().parent
NARROW = {
    "full_suite": False,
    "tests": ["fixture/selected"],
    "skip_reasons": {"fixture/omitted": "No changed coverage"},
}


def exercise():
    case = os.environ.get("CLI_FIXTURE")
    if case not in ("matched", "unavailable", "deadline"):
        return "unsupported"

    workspace = Path(os.environ["GITHUB_WORKSPACE"])

    def git(*args):
        return subprocess.check_output(
            ["git", *args], cwd=workspace, timeout=3, stderr=subprocess.DEVNULL
        )

    head = git("rev-parse", "--verify", "HEAD^{commit}").decode("ascii").strip()
    if (head != os.environ.get("FIXTURE_HEAD")
            or head != os.environ.get("ATTEMPT_HEAD")
            or head != os.environ.get("EXPECTED_PR_HEAD")
            or not all(os.environ.get(key) for key in ("DECISION_ID", "RUN_ID", "RUN_ATTEMPT"))):
        return "unbound"

    base = git("rev-parse", "--verify", "HEAD^1^{commit}").decode("ascii").strip()
    # This fixture exercises only its own synthetic changed.py change.
    diff = git("diff", "--no-ext-diff", "--no-renames", "--name-only", "-z",
               base, head, "--", "changed.py")
    if diff != b"changed.py\0":
        return "unsupported"

    expected = {
        "repo": "fixture/repo", "runner": "pytest", "base_sha": base,
        "head_sha": head, "changed_files": ["changed.py"],
    }
    received = threading.Event()
    release = threading.Event()

    class Handler(BaseHTTPRequestHandler):
        def do_POST(self):
            size = int(self.headers.get("Content-Length", "0"))
            if (self.path != "/selection" or not 0 < size <= 4096
                    or json.loads(self.rfile.read(size)) != expected):
                self.send_error(400)
                return
            received.set()
            if case == "deadline":
                # Hold headers until the client returns or the harness times out.
                release.wait(8)
                return
            if case == "unavailable":
                self.send_error(503)
                return
            self.send_response(200)
            self.end_headers()
            self.wfile.write(json.dumps({**NARROW, "confidence": 1}).encode())

        def log_message(self, *args):
            pass

    with tempfile.TemporaryDirectory() as tmp:
        binary = Path(tmp) / "ci-select"
        env = dict(os.environ, GOWORK="off", GOPROXY="off", GOSUMDB="off",
                   GOTOOLCHAIN="local", GOENV="off", GOFLAGS="", GOPRIVATE="",
                   GONOPROXY="none", CGO_ENABLED="0")
        subprocess.run(
            ["go", "build", "-mod=readonly", "-o", str(binary), "."],
            cwd=ACTION.parents[2] / "cli", env=env, check=True, timeout=120,
        )
        with HTTPServer(("127.0.0.1", 0), Handler) as server:
            worker = threading.Thread(target=server.serve_forever)
            worker.start()
            try:
                result = subprocess.run(
                    [str(binary), "-api", f"http://127.0.0.1:{server.server_port}/selection",
                     "-repo", "fixture/repo", "-base", base, "-head", head,
                     "-runner", "pytest", "-min-confidence", "0.9"],
                    input=diff, capture_output=True, check=True, timeout=6,
                    cwd=workspace,
                )
            finally:
                release.set()
                server.shutdown()
                worker.join()

    if not received.is_set():
        return "error"
    instruction = json.loads(result.stdout)
    if case == "matched" and instruction == NARROW:
        return "observed_narrow_advisory"
    if case in ("unavailable", "deadline") and instruction == {"full_suite": True}:
        return "observed_full_advisory"
    return "error"


if __name__ == "__main__":
    try:
        status = exercise()
    except (KeyError, OSError, ValueError, subprocess.SubprocessError):
        status = "error"
    with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
        print("cli_fixture_result=" + status, file=output)
