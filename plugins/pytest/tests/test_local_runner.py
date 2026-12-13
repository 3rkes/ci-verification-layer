import json
import os
from pathlib import Path
import subprocess
import sys

import pytest


PLUGIN = Path(__file__).resolve().parents[1]
PRIVATE = "SYNTHETIC_PRIVATE_ARG"
A = "civ_" + "1" * 32
B = "civ_" + "2" * 32
C = "civ_" + "3" * 32

DRIVER = """
from dataclasses import replace
from pathlib import Path
import sys

from civ_local_runner import Assignment, Inventory, Ledger, Scope, run

mode = sys.argv[1]
a, b = "civ_" + "1"*32, "civ_" + "2"*32
c = "civ_" + "3"*32
coverage_case = mode in {"measured", "owned"}
scope = Scope("fixture", "0"*40, "1"*40, "pytest", "inv", "decision", 17,
              "run", "attempt")
trusted = Assignment(scope, frozenset([a, c] if coverage_case else [a]),
                     frozenset([b]))
claim = trusted
if mode == "stale":
    claim = replace(trusted, scope=replace(scope, inventory_id="old"))
if mode == "wrong-attempt":
    claim = replace(trusted, scope=replace(scope, run_attempt_id="old"))
entries = (("test_cases.py::test_ok", a),
           ("test_cases.py::test_retry[SYNTHETIC_PRIVATE_ARG]", b))
if coverage_case:
    entries += (("test_cases.py::test_marked", c),)
if mode == "partial":
    entries = entries[:1]
inventory = Inventory("fixture", "1"*40, "pytest", "inv", entries)
def lookup(repo, run_id, attempt):
    return {("fixture", "run", "attempt"): trusted}.get((repo, run_id, attempt))
def checkout(root):
    assert root.resolve() == Path(__file__).resolve().parent / "checkout"
    if mode == "probe-error":
        raise OSError("synthetic probe failure")
    return "fixture", ("9"*40 if mode == "wrong-checkout" else "1"*40)

destination = Path("events")
if mode == "sink-error":
    destination.write_text("synthetic non-directory")
args = ["--rootdir=.", "-q", "-p", "pytest_rerunfailures", "--reruns=1",
        "test_cases.py"]
if mode == "early-stop":
    args.insert(0, "-x")
keys = frozenset([(a, 1), (b, 1), (b, 2)])
if coverage_case:
    keys |= {(c, 1)}
ledger = Ledger(trusted, True, keys)
owner = None
if mode == "owned":
    from coverage import Coverage
    owner = Coverage(data_file=None, config_file=False)
    owner.start()
    trace = sys.gettrace()
try:
    status, receipt = run(args, claim, inventory, checkout, lookup, destination)
finally:
    if owner is not None:
        assert Coverage.current() is owner and sys.gettrace() is trace
        owner.stop()
assert not receipt.complete(None)
assert not receipt.complete(replace(ledger, terminal=False))
assert not receipt.complete(replace(ledger, attempts=keys - {(b, 2)}))
assert not receipt.complete(replace(ledger, attempts=keys | {(b, 3)}))
assert not receipt.complete(replace(ledger, assignment=replace(
    trusted, scope=replace(scope, pr=18))))
if mode in {"shadow", "terminal"} or coverage_case:
    assert receipt.complete(ledger)
    assert receipt.failures[b, 1] == ("call", "failed")
elif mode in {"sink-error", "early-stop"}:
    assert not receipt.complete(ledger)
    assert receipt.failures[b, 1] == ("call", "failed")
    if mode == "sink-error":
        assert receipt.incomplete and not receipt.written
else:
    assert not receipt.complete(ledger)
    assert not receipt.written and not receipt.failures
# Distinguish a fixture assertion failure from an expected native exit 1.
Path("driver-finished").write_text(str(int(status)))
sys.exit(int(status))
"""


@pytest.mark.parametrize("mode", [
    "shadow", "terminal", "sink-error", "early-stop", "partial",
    "stale", "wrong-attempt", "wrong-checkout", "probe-error",
    "measured", "owned",
])
def test_native_full_suite(tmp_path, mode):
    driver = tmp_path / "driver.py"
    driver.write_text(DRIVER)
    tmp_path = tmp_path / "checkout"
    tmp_path.mkdir()
    coverage_case = mode in {"measured", "owned"}
    terminal = mode in {"terminal", "early-stop"}
    # Put the retrying case first so -x leaves an expected case unexecuted.
    (tmp_path / "test_cases.py").write_text(
        "from pathlib import Path\n"
        "import pytest\n"
        "def record(value):\n"
        "    with Path('native-order').open('a') as stream:\n"
        "        print(value, file=stream)\n"
        f"@pytest.mark.parametrize('x', ['{PRIVATE}'])\n"
        "def test_retry(x):\n"
        "    import retry_helper\n"
        "    retry_helper.touch()\n"
        "    record('retry')\n"
        "    attempts = Path('native-order').read_text().splitlines()\n"
        f"    assert attempts.count('retry') == 2 and {not terminal!r}\n"
        "def test_ok():\n"
        "    import ok_helper\n"
        "    ok_helper.touch()\n"
        "    record('ok')\n"
    )
    for helper in ("ok_helper", "retry_helper"):
        (tmp_path / (helper + ".py")).write_text("def touch():\n    return 1\n")
    if coverage_case:
        with (tmp_path / "test_cases.py").open("a") as stream:
            stream.write("@pytest.mark.skip(reason='synthetic')\n"
                         "def test_marked():\n    raise AssertionError()\n")
    selector = f"test_cases.py::test_retry[{PRIVATE}]"
    old_map = tmp_path / "legacy-map"
    old_map.write_text(json.dumps(dict(
        version="civ-local-test-id-map.v1", repo="fixture",
        head_sha="1" * 40, runner="pytest",
        entries=[dict(native_id=selector, test_id="civ_" + "3" * 32)])))
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(("CIV_", "PYTEST_"))}
    env.update(PYTHONPATH=os.pathsep.join((str(PLUGIN), str(tmp_path))),
               PYTEST_DISABLE_PLUGIN_AUTOLOAD="1", CIV_FULL_RUN=str(int(coverage_case)),
               CIV_EVENTS_DIR=str(tmp_path / "legacy-events"),
               CIV_REPO="fixture", CIV_HEAD_SHA="1" * 40, CIV_RUN_ID="run",
               CIV_ATTEMPT_ID="attempt", CIV_TEST_ID_MAP=str(old_map))
    args = ["--rootdir=.", "-q", "-p", "pytest_rerunfailures",
            "--reruns=1", "test_cases.py"]
    if mode == "early-stop":
        args.insert(0, "-x")
    baseline = subprocess.run(
        [sys.executable, "-m", "pytest", *args], cwd=tmp_path, env=env,
        capture_output=True, text=True)
    assert baseline.returncode == int(terminal), baseline.stdout + baseline.stderr
    order = tmp_path / "native-order"
    expected = ["retry", "retry"] if mode == "early-stop" else ["retry", "retry", "ok"]
    assert order.read_text().splitlines() == expected
    order.unlink()

    # Explicitly request the old module through native plugin discovery.
    # The shadow entry point must keep it blocked even on preflight failure.
    env["PYTEST_PLUGINS"] = "ci_verification_pytest"
    result = subprocess.run(
        [sys.executable, str(driver), mode], cwd=tmp_path, env=env,
        capture_output=True, text=True)
    assert (tmp_path / "driver-finished").exists(), result.stdout + result.stderr
    assert result.returncode == baseline.returncode
    assert order.read_text().splitlines() == expected
    assert not (tmp_path / "legacy-events").exists()

    events = tmp_path / "events"
    files = list(events.glob("*.json")) if events.is_dir() else []
    assert len(files) == {"shadow": 3, "terminal": 3, "early-stop": 2,
                          "measured": 4, "owned": 4}.get(mode, 0)
    observed = {}
    for path in files:
        payload = path.read_text()
        assert PRIVATE not in path.name + payload and selector not in payload
        event = json.loads(payload)
        if mode == "measured" and event["test_id"] == A:
            assert "ok_helper.py" in event["coverage"]
            assert "retry_helper.py" not in event["coverage"]
        elif mode == "measured" and event["test_id"] == C:
            assert event["result"] == "skipped" and event["coverage"] == []
        else:
            assert "coverage" not in event
        observed[event["test_id"], event["test_attempt"]] = event["result"]
    if files:
        assert observed[B, 1] == "failed"
        assert observed[B, 2] == ("failed" if terminal else "passed")
        if mode != "early-stop":
            assert observed[A, 1] == "passed"
