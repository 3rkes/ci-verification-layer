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
    ids = ["example.invalid/fixture:" + name for name in
           ("TestOutcome", "TestOutcome/nested", "TestSkipped")]
    decision = dict(decision_id="decision", repo="repo", head_sha=head, runner="go",
                    full_suite=False, selected=[], skipped=[dict(test_id=x) for x in ids])
    trusted = {("repo", "run", a): ("decision", 1, head, "go") for a in ("first", "second")}
    consumer = MissComparison(trusted)
    cases = [("first", True, False), ("second", False, False),
             ("unwritable-pass", False, True), ("unwritable-fail", True, True),
             ("missing-attempt", True, False), ("decode-error", False, False)]
    for index, (attempt, failure, broken) in enumerate(cases, start=1):
        artifact = tmp_path / attempt
        if broken:
            artifact = tmp_path / "missing" / attempt
        env = dict(os.environ, INJECT_BAD_LINE=str(int(attempt == "decode-error")), CAPTURE=str(tmp_path), REAL_GO=real_go,
                   PATH=str(tmp_path) + os.pathsep + os.environ["PATH"],
                   GOTEST_EVENTS=str(artifact), GOTEST_REPO="repo",
                   GOTEST_HEAD_SHA=head, GOTEST_RUN_ID="run", GOTEST_ATTEMPT_ID="" if attempt == "missing-attempt" else attempt,
                   GOTEST_FIXTURE_FAIL=str(int(failure)))
        cmd = subprocess.run([wrapper, "-count=2", "-coverprofile=" + str(tmp_path / "pkg.cover"), "."],
                             cwd=PLUGIN / "testdata/fixture", env=env, capture_output=True)
        assert cmd.returncode == int(failure)
        assert cmd.stdout == (tmp_path / "stdout").read_bytes()
        assert cmd.stderr == (tmp_path / "stderr").read_bytes()
        assert (tmp_path / "calls").read_text().splitlines() == ["call"] * index
        assert "fixture/value.go:" in (tmp_path / "pkg.cover").read_text()
        if broken or attempt in ("missing-attempt", "decode-error"):
            assert not artifact.exists()
            continue
        native = [json.loads(line) for line in cmd.stdout.splitlines()]
        native = [r for r in native if r.get("Test") and r["Action"] in ("pass", "fail", "skip")]
        records = [json.loads(line) for line in artifact.read_bytes().splitlines()]
        assert len(records) == len(native) == 6
        for row, event in zip(native, records):
            EVENT.validate(event)
            assert event["test_id"] == row["Package"] + ":" + row["Test"]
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
            (test, n) for test in ids for n in (1, 2)}
    assert len(consumer.observations) == 12
    assert consumer.count() == 4
    # Measured-empty is valid but conflicts with the original unmeasured event.
    event = records[0]
    EVENT.validate(dict(event, coverage=[]))
    assert not EVENT.is_valid(dict(event, coverage=None))
    with pytest.raises(IncompleteEvidence, match="conflicting observation"):
        consumer.observe(decision, 1, dict(event, coverage=[]))
    assert consumer.observations[tuple(event[k] for k in IDENTITY)] == event
