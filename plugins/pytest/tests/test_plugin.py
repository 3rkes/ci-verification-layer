from datetime import datetime, timezone
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import sys

import pytest


CONTRACT = runpy.run_path(str(Path(__file__).resolve().parents[3] / "api/test_contracts.py"))
EVENT = CONTRACT["EVENT"]


# Allocated independently of the private native identifiers.
TOKENS = {name: f"civ_{index:032x}" for index, name in enumerate(
    ("left", "right", "fail", "setup", "teardown", "skip", "marked", "flaky"), start=1)}
CANARY = "synthetic-private-argument"


def id_map():
    entries = [{"native_id": "test_sample.py::test_" + name, "test_id": token}
               for name, token in TOKENS.items() if name != "flaky"]
    entries.append({"native_id": f"test_flaky.py::test_flaky[{CANARY}]",
                    "test_id": TOKENS["flaky"]})
    return dict(version="civ-local-test-id-map.v1", repo="fixture",
                head_sha="1" * 40, runner="pytest", entries=entries)


@pytest.fixture
def project(tmp_path):
    (tmp_path / "private-map.json").write_text(json.dumps(id_map()))
    return shutil.copytree(Path(__file__).parent / "fixture", tmp_path / "suite")


def run(project, output, *args, full=False, attempt="a"):
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(("CIV_", "PYTEST_"))}
    env.update(CIV_REPO="fixture", CIV_HEAD_SHA="1" * 40, CIV_RUN_ID="opaque-run",
               CIV_ATTEMPT_ID=attempt, CIV_FULL_RUN=str(int(full)))
    mapping = project.parent / "private-map.json"
    if mapping.exists():
        env["CIV_TEST_ID_MAP"] = str(mapping)
    if output is not None:
        env["CIV_EVENTS_DIR"] = str(output)
    result = subprocess.run(
        [sys.executable, "-m", "pytest", "-q", "--tb=no", *args],
        cwd=project, env=env, capture_output=True, text=True,
    )
    if output and output.is_dir():
        for event in events(output):
            EVENT.validate(event)
    return result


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
                "setup": "error", "teardown": "error", "skip": "skipped", "marked": "skipped"}
    for name, outcome in expected.items():
        event = by_id[TOKENS[name]]
        assert event["version"] == "test-events.v1"
        assert event["test_attempt"] == 1
        assert (event["repo"], event["head_sha"], event["run_id"], event["run_attempt_id"],
                event["runner"]) == ("fixture", "1" * 40, "opaque-run", "a", "pytest")
        assert event["result"] == outcome
        assert "private" not in json.dumps(event)
    assert by_id[TOKENS["marked"]]["coverage"] == []
    empty = by_id[TOKENS["marked"]]
    assert not EVENT.is_valid({**empty, "coverage": None})
    assert not EVENT.is_valid({**empty, "coverage": ["../outside"]})
    for name, other in (("left", "right"), ("right", "left")):
        paths = by_id[TOKENS[name]]["coverage"]
        assert name + ".py" in paths and other + ".py" not in paths
    assert run(project, output, attempt="b").returncode == 1
    later = [event for event in events(output) if event["run_attempt_id"] == "b"]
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
    assert "coverage" not in observed[TOKENS["left"]]
    assert "right.py" in observed[TOKENS["right"]]["coverage"]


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
    (project / "test_flaky.py").write_text(f"""
import pytest

calls = 0

@pytest.mark.parametrize("value", ["{CANARY}"])
def test_flaky(value):
    global calls
    calls += 1
    assert calls == 2
""")
    args = ["--reruns", "1", "test_flaky.py"]
    output = tmp_path / "events"
    baseline = run(project, None, "-p", "no:ci_verification", *args)
    assert baseline.returncode == 0 and "1 passed, 1 rerun" in baseline.stdout
    decision = CONTRACT["example"]("selection")
    decision["head_sha"] = "1" * 40
    decision["repo"] = "fixture"
    decision["skipped"][0]["test_id"] = TOKENS["flaky"]
    bindings = {("fixture", "opaque-run", attempt):
                (decision["decision_id"], 17, decision["head_sha"], "pytest")
                for attempt in ("a", "b")}
    consumer = CONTRACT["MissComparison"](bindings)
    for attempt in ("a", "b"):
        result = run(project, output, *args, full=True, attempt=attempt)
        assert result.returncode == baseline.returncode
        assert "1 passed, 1 rerun" in result.stdout
        batch = sorted((e for e in events(output) if e["run_attempt_id"] == attempt),
                       key=lambda e: e["test_attempt"])
        assert [e["result"] for e in batch] == ["failed", "passed"]
        assert [e["test_attempt"] for e in batch] == [1, 2]
        assert all(e["test_id"] == TOKENS["flaky"] for e in batch)
        assert all("coverage" not in e for e in batch)
        for event in batch:
            consumer.observe(decision, 17, event)
            consumer.observe(decision, 17, json.loads(json.dumps(event)))
    assert len(events(output)) == len(consumer.observations) == 4
    for path in output.iterdir():
        for private in (CANARY, "test_flaky.py::test_flaky"):
            assert private not in path.name and private.encode() not in path.read_bytes()
    assert consumer.count() == 2
    original = next(iter(consumer.observations.values()))
    with pytest.raises(CONTRACT["IncompleteEvidence"], match="conflicting observation"):
        consumer.observe(decision, 17, {**original, "result": "skipped"})
    assert original in consumer.observations.values()
    broken = run(project, project / "left.py" / "events", *args, full=True)
    assert broken.returncode == baseline.returncode and "1 passed, 1 rerun" in broken.stdout


def test_missing_run_identity_leaves_native_outcome(project, tmp_path):
    output = tmp_path / "events"
    result = run(project, output, "-k", "left", attempt="")
    assert result.returncode == 0
    assert not output.exists()


def test_timing_comes_from_native_phase_reports(project, tmp_path):
    (project / "conftest.py").write_text("""
import pytest

@pytest.fixture(autouse=True)
def pause():
    from time import sleep
    sleep(0.025)
""")
    output = tmp_path / "events"
    before = datetime.now(timezone.utc)
    result = run(project, output, "-k", "left")
    after = datetime.now(timezone.utc)
    assert result.returncode == 0
    event, = events(output)
    assert event["duration_ms"] >= 24
    assert before <= datetime.fromisoformat(event["observed_at"].replace("Z", "+00:00")) <= after


@pytest.mark.parametrize("case", [
    "missing", "malformed", "version", "repo", "head_sha", "runner", "bad-token",
    "duplicate-native", "duplicate-token", "duplicate-key", "oversized",
])
def test_invalid_mapping_preserves_native_result(project, tmp_path, case):
    path = tmp_path / "private-map.json"
    mapping = id_map()
    entries = mapping["entries"]
    if case in ("version", "repo", "head_sha", "runner"):
        mapping[case] = "mismatch"
    elif case == "duplicate-native":
        entries[1]["native_id"] = entries[0]["native_id"]
    elif case == "duplicate-token":
        entries[1]["test_id"] = entries[0]["test_id"]
    elif case == "bad-token":
        entries[0]["test_id"] = entries[0]["native_id"]
    data = json.dumps(mapping)
    if case == "malformed":
        data = "{"
    elif case == "duplicate-key":
        data = '{"repo":"other",' + data[1:]
    elif case == "oversized":
        data += " " * (4 * 1024 * 1024)
    path.write_text(data)
    if case == "missing":
        path.unlink()
    output = tmp_path / "events"
    args = ["-k", "left or fail"]
    baseline = run(project, None, "-p", "no:ci_verification", *args)
    result = run(project, output, *args, full=True)
    assert result.returncode == baseline.returncode == 1
    summary = "1 failed, 1 passed, 5 deselected"
    assert summary in result.stdout and summary in baseline.stdout
    assert not output.exists()


def test_partial_mapping_keeps_only_approved_observations(project, tmp_path):
    mapping = id_map()
    mapping["entries"] = mapping["entries"][:1]
    (tmp_path / "private-map.json").write_text(json.dumps(mapping))
    output = tmp_path / "events"
    result = run(project, output, "-k", "left or fail")
    assert result.returncode == 1
    event, = events(output)
    assert event["test_id"] == TOKENS["left"]


def test_catalog_binding_in_a_native_shadow_run(project, tmp_path):
    # A caller-owned snapshot and permanent registrations, independent of collection order.
    selected_id, omitted_id = TOKENS["left"], TOKENS["flaky"]
    private = f"test_cases.py::test_case[{CANARY}]"
    ordinary = "test_cases.py::test_pass"
    catalog = {selected_id: private, omitted_id: ordinary}
    (project / "test_sample.py").unlink()
    (project / "test_cases.py").write_text(f"""
import pytest

@pytest.mark.parametrize("value", ["{CANARY}"])
def test_case(value):
    assert value

def test_pass():
    assert False, "synthetic omitted failure"
""")
    mapping = id_map()
    mapping["entries"] = [dict(native_id=native, test_id=alias)
                          for alias, native in catalog.items()]
    (tmp_path / "private-map.json").write_text(json.dumps(mapping))
    discovered = run(project, None, "-p", "no:ci_verification", "--collect-only")
    assert discovered.returncode == 0
    native_ids = [line for line in discovered.stdout.splitlines() if "::" in line]
    snapshot = "registered-snapshot"
    request = dict(CONTRACT["example"]("request"), repo="fixture", head_sha="1" * 40,
                   inventory_id=snapshot, inventory=[selected_id, omitted_id])
    decision = dict(CONTRACT["example"]("selection"), repo="fixture", head_sha="1" * 40,
                    inventory_id=snapshot)
    decision["selected"][0]["test_id"] = selected_id
    decision["skipped"][0]["test_id"] = omitted_id

    def resolve(collected, trusted_snapshot):
        if (trusted_snapshot != request["inventory_id"]
                or sorted(collected) != sorted(catalog.values())):
            return None
        selected = CONTRACT["subset_or_full"](request, lambda: decision, lambda: 1, 0.9)
        return [catalog[item["test_id"]] for item in selected] if selected else None

    assert resolve(native_ids, "previous-snapshot") is None
    assert resolve(native_ids[:1], snapshot) is None
    selectors = resolve(native_ids, snapshot)
    assert selectors == [private]
    subset = tmp_path / "subset"
    assert run(project, subset, *selectors).returncode == 0
    assert [event["test_id"] for event in events(subset)] == [selected_id]

    output = tmp_path / "shadow"
    baseline = run(project, None, "-p", "no:ci_verification")
    result = run(project, output, full=True)
    assert result.returncode == baseline.returncode == 1
    assert all("1 failed, 1 passed" in r.stdout for r in (result, baseline))
    observed = events(output)
    assert {e["test_id"]: e["result"] for e in observed} == {
        selected_id: "passed", omitted_id: "failed"}
    bindings = {("fixture", "opaque-run", "a"): ("decision-7", 17, "1" * 40, "pytest")}
    consumer = CONTRACT["MissComparison"](bindings)
    # Simulate loss of the selected case's observation after a full native run.
    delivered = [e for e in observed if e["test_id"] == omitted_id]
    for event in delivered:
        consumer.observe(decision, 17, event)
    expected_attempts = {(selected_id, 1), (omitted_id, 1)}
    consumer.incomplete = {(e["test_id"], e["test_attempt"]) for e in delivered} != expected_attempts
    with pytest.raises(CONTRACT["IncompleteEvidence"]):
        consumer.count()
    miss, = consumer.misses.values()
    assert miss["test_id"] == omitted_id
    exported = json.dumps([request, decision, miss])
    for folder in (subset, output):
        for path in folder.iterdir():
            exported += path.name + path.read_text()
    for marker in (CANARY, private, ordinary):
        assert marker not in exported
