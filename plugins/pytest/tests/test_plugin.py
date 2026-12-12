import json
import os
from pathlib import Path
import shutil
import subprocess
import sys

import pytest


@pytest.fixture
def project(tmp_path):
    return shutil.copytree(Path(__file__).parent / "fixture", tmp_path / "suite")


def run(project, output, *args, full=False, attempt="a"):
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(("CIV_", "PYTEST_"))}
    env.update(CIV_REPO="fixture", CIV_HEAD_SHA="1" * 40, CIV_RUN_ID="opaque-run",
               CIV_ATTEMPT_ID=attempt, CIV_FULL_RUN=str(int(full)))
    if output is not None:
        env["CIV_EVENTS_DIR"] = str(output)
    return subprocess.run(
        [sys.executable, "-m", "pytest", "-q", "--tb=no", *args],
        cwd=project, env=env, capture_output=True, text=True,
    )


def events(path):
    return [json.loads(file.read_text()) for file in path.glob("*.json")]


def test_local_contract_and_coverage(project, tmp_path):
    output = tmp_path / "events"
    result = run(project, output, full=True)
    assert result.returncode == 1, result.stdout
    observed = events(output)
    assert len(observed) == 7
    by_id = {e["test_id"]: e for e in observed}
    expected = {"left": "passed", "right": "passed", "fail": "failed",
                "setup": "failed", "teardown": "failed", "skip": "skipped", "marked": "skipped"}
    for name, outcome in expected.items():
        event = by_id["test_sample.py::test_" + name]
        assert set(event) == {"repo", "head_sha", "run_id", "attempt_id", "runner",
                              "test_id", "outcome", "phases", "coverage"}
        assert (event["repo"], event["head_sha"], event["run_id"], event["attempt_id"],
                event["runner"]) == ("fixture", "1" * 40, "opaque-run", "a", "pytest")
        assert event["outcome"] == outcome
        assert "private" not in json.dumps(event)
    assert by_id["test_sample.py::test_marked"]["coverage"] == []
    assert by_id["test_sample.py::test_setup"]["phases"] == {
        "setup": "failed", "teardown": "passed"}
    assert by_id["test_sample.py::test_teardown"]["phases"]["teardown"] == "failed"
    for name, other in (("left", "right"), ("right", "left")):
        paths = by_id["test_sample.py::test_" + name]["coverage"]
        assert name + ".py" in paths and other + ".py" not in paths
    assert run(project, output, full=True).returncode == 1
    assert events(output) == observed
    assert run(project, output, attempt="b").returncode == 1
    later = [event for event in events(output) if event["attempt_id"] == "b"]
    assert len(events(output)) == 14 and len(later) == 7
    assert all("coverage" not in event for event in later)


@pytest.mark.parametrize(("args", "status", "summary"), [
    (["-k", "left or right"], 0, "2 passed, 5 deselected"),
    ([], 1, "1 failed, 3 passed, 2 skipped, 2 errors"),
])
def test_reporting_failure_matches_disabled(project, tmp_path, args, status, summary):
    # ENOTDIR injects a real sink exception after each observed test.
    broken = project / "left.py" / "events"
    for output, flags in [(None, ["-p", "no:ci_verification"]),
                          (tmp_path / "events", []), (broken, [])]:
        result = run(project, output, *flags, *args, full=True)
        assert result.returncode == status, result.stdout
        assert summary in result.stdout
    assert not broken.exists()
