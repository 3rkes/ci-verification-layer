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


@pytest.mark.parametrize(("args", "status", "summary"), [
    (["-k", "left or right"], 0, "2 passed, 5 deselected"),
    ([], 1, "1 failed, 3 passed, 2 skipped, 2 errors"),
])
def test_initialization_failure_matches_disabled(project, tmp_path, args, status, summary):
    (project / "conftest.py").write_text("""
from pathlib import Path
import pytest

@pytest.hookimpl(tryfirst=True)
def pytest_configure(config):
    plugin = config.pluginmanager.get_plugin("ci_verification")
    if plugin is None:
        return
    def broken(*args):
        Path("injected").touch()
        raise RuntimeError("injected reporter construction failure")
    plugin.Reporter = broken
""")
    output = tmp_path / "events"
    for flags in (["-p", "no:ci_verification"], []):
        result = run(project, output, *flags, *args, full=True)
        assert result.returncode == status, result.stdout
        assert summary in result.stdout
        assert (project / "injected").exists() == (not flags)
    assert not output.exists()


@pytest.mark.parametrize("method", ["start", "stop"])
def test_partial_collector_failure(project, tmp_path, method):
    (project / "conftest.py").write_text(f"""
from pathlib import Path
from coverage import Coverage
import sys

original = Coverage.{method}

def broken_once(self):
    Coverage.{method} = original
    if "{method}" == "start":
        original(self)
    Path("injected").touch()
    raise RuntimeError("injected collector failure")

Coverage.{method} = broken_once

def pytest_sessionfinish():
    assert Coverage.current() is None
    assert sys.gettrace() is None
""")
    output = tmp_path / "events"
    result = run(project, output, "-k", "left or right", full=True)
    assert result.returncode == 0, result.stdout
    assert (project / "injected").exists()
    observed = {e["test_id"]: e for e in events(output)}
    assert "coverage" not in observed["test_sample.py::test_left"]
    assert "right.py" in observed["test_sample.py::test_right"]["coverage"]


def test_existing_coverage_owner(project, tmp_path):
    (project / "conftest.py").write_text("""
from coverage import Coverage
import sys

owner = Coverage(data_file=None, config_file=False)
owner.start()
trace = sys.gettrace()

def pytest_sessionfinish():
    assert Coverage.current() is owner
    assert sys.gettrace() is trace
    owner.stop()
""")
    output = tmp_path / "events"
    result = run(project, output, "-k", "left or right", full=True)
    assert result.returncode == 0, result.stdout
    observed = events(output)
    assert len(observed) == 2 and all("coverage" not in e for e in observed)


def test_native_rerun_preserves_each_execution(project, tmp_path):
    (project / "test_flaky.py").write_text("""
calls = 0

def test_flaky():
    global calls
    calls += 1
    assert calls == 2
""")
    args = ["--reruns", "1", "test_flaky.py"]
    output = tmp_path / "events"
    baseline = run(project, None, "-p", "no:ci_verification", *args)
    assert baseline.returncode == 0 and "1 passed, 1 rerun" in baseline.stdout
    snapshots = []
    for attempt in ("a", "a", "b"):
        result = run(project, output, *args, full=True, attempt=attempt)
        assert result.returncode == baseline.returncode
        assert "1 passed, 1 rerun" in result.stdout
        batch = sorted((e for e in events(output) if e["attempt_id"] == attempt),
                       key=lambda e: e.get("occurrence", 1))
        assert [e["outcome"] for e in batch] == ["failed", "passed"]
        assert [e.get("occurrence", 1) for e in batch] == [1, 2]
        assert [e["phases"]["call"] for e in batch] == ["failed", "passed"]
        assert all(e["test_id"] == "test_flaky.py::test_flaky" for e in batch)
        assert all("coverage" not in e for e in batch)
        snapshots.append({p.name: p.read_bytes() for p in output.glob("*.json")})
    assert snapshots[0] == snapshots[1]
    assert len(snapshots[2]) == 4
    assert snapshots[0].items() <= snapshots[2].items()
    broken = run(project, project / "left.py" / "events", *args, full=True)
    assert broken.returncode == baseline.returncode and "1 passed, 1 rerun" in broken.stdout
