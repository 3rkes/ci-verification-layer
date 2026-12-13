"""Validate the executable's artifacts with the repository's consumer and schema."""
import json
import os
import shutil
import subprocess
import sys
from datetime import datetime
from pathlib import Path

import pytest

PLUGIN = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(PLUGIN.parents[1] / "api"))
from test_contracts import EVENT, IDENTITY, IncompleteEvidence, MissComparison


def test_native_deliveries(tmp_path):
    wrapper = tmp_path / "gotest"
    subprocess.run(["go", "build", "-o", wrapper, "."], cwd=PLUGIN, check=True)
    real_go = shutil.which("go")
    shim = tmp_path / "go"
    shim.write_text("""#!/bin/sh
echo call >> "$CAPTURE/calls"
"$REAL_GO" "$@" > "$CAPTURE/stdout" 2> "$CAPTURE/stderr"
status=$?
if [ "$INJECT_BAD_LINE" = 1 ]; then echo invalid >> "$CAPTURE/stdout"; fi
cat "$CAPTURE/stdout"
cat "$CAPTURE/stderr" >&2
exit "$status"
""")
    shim.chmod(0o700)
    head = "a" * 40
    canary = "FAKE_PRIVATE+param=@42"
    names = ["example.invalid/fixture:" + name for name in
             ("TestOutcome", "TestOutcome/nested/" + canary, "TestSkipped")]
    ids = ["civ_" + suffix * 32 for suffix in ("a", "3", "b")]
    lookup = dict(zip(names, ids))
    entries = [dict(native_id=n, test_id=t) for n, t in lookup.items()]
    mapping = dict(version="civ-local-test-id-map.v1", repo="repo",
                   head_sha=head, runner="go", entries=entries)
    private_map = tmp_path / "private-map.json"
    reports = tmp_path / "reports"
    reports.mkdir()
    decision = dict(decision_id="decision", repo="repo", head_sha=head, runner="go",
                    full_suite=False, selected=[], skipped=[dict(test_id=x) for x in ids])
    trusted = {("repo", "run", a): ("decision", 1, head, "go") for a in ("first", "second", "partial")}
    consumer = MissComparison(trusted)
    cases = [("first", True, False), ("second", False, False),
             ("unwritable-pass", False, True), ("unwritable-fail", True, True),
             ("missing-attempt", True, False), ("decode-error", False, False)]
    invalid = {
        "absent": None, "malformed": "{", "oversized": " " * (4 * 1024**2 + 1),
        "duplicate-key": json.dumps(mapping).replace('"repo":', '"repo":"other","repo":'), "wrong-repo": dict(mapping, repo="other"),
        "wrong-head": dict(mapping, head_sha="b"*40), "wrong-runner": dict(mapping, runner="jest"),
        "duplicate-native": dict(mapping, entries=entries+[dict(entries[0], test_id="civ_"+"f"*32)]),
        "duplicate-wire": dict(mapping, entries=entries+[dict(entries[0], native_id="other")]),
        "bad-token": dict(mapping, entries=[dict(entries[0], test_id=names[0])]),
        "unknown": dict(mapping, entries=[dict(entries[0], native_id="never-ran")]),
    }
    cases.extend((name, True, False) for name in invalid)
    cases.append(("partial", True, False))
    for index, (attempt, failure, broken) in enumerate(cases, start=1):
        artifact = reports / attempt
        config = invalid.get(attempt, mapping)
        if attempt == "partial":
            config = dict(mapping, entries=[entries[0], entries[2]])
        if config is None:
            private_map.unlink(missing_ok=True)
        else:
            private_map.write_text(config if isinstance(config, str) else json.dumps(config))
        if broken:
            artifact = tmp_path / "missing" / attempt
        env = dict(os.environ, INJECT_BAD_LINE=str(int(attempt == "decode-error")), CAPTURE=str(tmp_path), REAL_GO=real_go,
                   PATH=str(tmp_path) + os.pathsep + os.environ["PATH"],
                   CIV_TEST_ID_MAP=str(private_map), GOTEST_EVENTS=str(artifact), GOTEST_REPO="repo",
                   GOTEST_HEAD_SHA=head, GOTEST_RUN_ID="run", GOTEST_ATTEMPT_ID="" if attempt == "missing-attempt" else attempt,
                   GOTEST_FIXTURE_FAIL=str(int(failure)))
        cmd = subprocess.run([wrapper, "-count=2", "-coverprofile=" + str(tmp_path / "pkg.cover"), "."],
                             cwd=PLUGIN / "testdata/fixture", env=env, capture_output=True)
        assert cmd.returncode == int(failure)
        assert cmd.stdout == (tmp_path / "stdout").read_bytes()
        assert cmd.stderr == (tmp_path / "stderr").read_bytes()
        assert (tmp_path / "calls").read_text().splitlines() == ["call"] * index
        assert "fixture/value.go:" in (tmp_path / "pkg.cover").read_text()
        assert canary.encode() in cmd.stdout
        if broken or attempt in invalid or attempt in ("missing-attempt", "decode-error"):
            assert not artifact.exists()
            continue
        native = [json.loads(line) for line in cmd.stdout.splitlines()]
        native = [r for r in native if r.get("Test") and r["Action"] in ("pass", "fail", "skip")]
        records = [json.loads(line) for line in artifact.read_bytes().splitlines()]
        assert len(native) == 6
        expected_ids = ids
        if attempt == "partial":
            native = [r for r in native if canary not in r["Test"]]
            expected_ids = [ids[0], ids[2]]
        assert len(records) == len(native)
        assert all(n.encode() not in artifact.read_bytes() for n in names)
        assert canary.encode() not in artifact.read_bytes()
        for row, event in zip(native, records):
            EVENT.validate(event)
            assert event["test_id"] == lookup[row["Package"] + ":" + row["Test"]]
            assert event["observed_at"].endswith("Z")
            assert datetime.fromisoformat(event["observed_at"].replace("Z", "+00:00")) == datetime.fromisoformat(row["Time"].replace("Z", "+00:00"))
            assert event["duration_ms"] == round(row["Elapsed"] * 1000)
            assert event["result"] == {"pass": "passed", "fail": "failed", "skip": "skipped"}[row["Action"]]
            assert event["run_attempt_id"] == attempt
            assert "coverage" not in event
            consumer.observe(decision, 1, event)
        # Redeliver the saved artifact, without invoking the runner again.
        for line in artifact.read_bytes().splitlines():
            consumer.observe(decision, 1, json.loads(line))
        assert {(e["test_id"], e["test_attempt"]) for e in records} == {
            (test, n) for test in expected_ids for n in (1, 2)}
    assert len(consumer.observations) == 16
    partial_ids = {e["test_id"] for e in consumer.observations.values() if e["run_attempt_id"] == "partial"}
    assert set(ids) - partial_ids == {ids[1]}
    assert len(consumer.misses) == 6  # Observed occurrences; the partial inventory is incomplete.
    assert {p.name for p in reports.iterdir()} == {"first", "second", "partial"}
    # Measured-empty is valid but conflicts with the original unmeasured event.
    event = records[0]
    EVENT.validate(dict(event, coverage=[]))
    assert not EVENT.is_valid(dict(event, coverage=None))
    with pytest.raises(IncompleteEvidence, match="conflicting observation"):
        consumer.observe(decision, 1, dict(event, coverage=[]))
    assert consumer.observations[tuple(event[k] for k in IDENTITY)] == event


@pytest.mark.skipif(sys.platform != "linux", reason="isolated coverage requires Linux")
@pytest.mark.parametrize("fail", [False, True])
def test_isolated_coverage(tmp_path, fail):
    wrapper = tmp_path / "gotest"
    subprocess.run(["go", "build", "-o", wrapper, "."], cwd=PLUGIN, check=True)
    fixture = PLUGIN / "testdata/isolated"
    names = ["TestExact", "TestExactPrefix", "TestEmpty", "TestMeasurementFailure", "TestNativeFailure"]
    tokens = ["civ_" + format(i, "032x") for i in range(len(names))]
    head = "a" * 40
    entries = [dict(native_id="example.invalid/isolated:" + name, test_id=token)
               for name, token in zip(names, tokens)]
    mapping = tmp_path / "private-map"
    mapping.write_text(json.dumps(dict(version="civ-local-test-id-map.v1", repo="repo",
                                       head_sha=head, runner="go", entries=entries)))
    real_go = shutil.which("go")
    shim = tmp_path / "go"
    shim.write_text("""#!/bin/sh
if [ "$*" = 'test -json -count=1 ./...' ]; then
  "$REAL_GO" "$@" > "$CAPTURE/stdout" 2> "$CAPTURE/stderr"
  status=$?
  cat "$CAPTURE/stdout"
  cat "$CAPTURE/stderr" >&2
  exit "$status"
fi
exec "$REAL_GO" "$@"
""")
    shim.chmod(0o700)
    artifact = tmp_path / "report"
    env = dict(os.environ, GOTEST_ISOLATED_COVERAGE="customer-full-ci", GOFLAGS="",
               GOTEST_EVENTS=str(artifact), GOTEST_REPO="repo", GOTEST_HEAD_SHA=head,
               GOTEST_RUN_ID="run", GOTEST_ATTEMPT_ID="1", CIV_TEST_ID_MAP=str(mapping),
               GOTEST_FIXTURE_FAIL=str(int(fail)), REAL_GO=real_go, CAPTURE=str(tmp_path),
               PATH=str(tmp_path) + os.pathsep + os.environ["PATH"])
    result = subprocess.run([wrapper, "-count=1", "./..."], cwd=fixture, env=env, capture_output=True)
    assert result.returncode == int(fail)
    assert result.stdout == (tmp_path / "stdout").read_bytes()
    assert result.stderr == (tmp_path / "stderr").read_bytes()
    records = [json.loads(line) for line in artifact.read_bytes().splitlines()]
    for record in records:
        EVENT.validate(record)
    assert len(records) == len(tokens)
    by_id = {row["test_id"]: row for row in records}
    prefix = "plugins/gotest/testdata/isolated/"
    assert by_id[tokens[0]]["coverage"] == [prefix + "value.go"]
    assert by_id[tokens[1]]["coverage"] == [prefix + "empty.go"]
    assert by_id[tokens[2]]["coverage"] == []
    assert by_id[tokens[3]]["result"] == "passed" and "coverage" not in by_id[tokens[3]]
    assert by_id[tokens[4]]["result"] == ("failed" if fail else "passed")
    if fail:
        assert "coverage" not in by_id[tokens[4]]
    assert all(name.encode() not in artifact.read_bytes() for name in names)
