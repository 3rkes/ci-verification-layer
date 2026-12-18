"""Fixture-local acceptance of the approved reader and accounting sources."""
import hashlib
import json
import os
import subprocess
import tempfile
import time
from collections import Counter
from datetime import datetime
from fractions import Fraction
from pathlib import Path
from unittest import TestCase

here = Path(__file__).resolve().parent
main = here.parents[1]
base = "967065433d320730ae1d9904b14d894bfbefae89"
blob = "afed28c20367ec4b3e35a30bf7068bef6f284b97"
reader = "948b2ec9e117fe8e8396d9ad3cd643615c7c2ec5"
account = "ebe32a057575611771020bc410bbf87b6da92a5d"
attempts = {"first": 1, "second": 2}
jobs = {"build": "1", "missing": "2", "reversed": "3"}
check = TestCase()


def run(path, *args, data=None):
    env = os.environ.copy()
    if args[0] == "go":
        env = {k: env[k] for k in ("PATH", "HOME", "TMPDIR") if k in env}
        env.update(GOENV="off", GOWORK="off", GOFLAGS="-mod=readonly", GOPROXY="off",
                   GONOPROXY="none", GOSUMDB="off", GOVCS="*:off", GOTOOLCHAIN="local",
                   CGO_ENABLED="0", GOTELEMETRY="off")
    return subprocess.run(args, cwd=path, env=env, input=data, text=True, check=True,
                          stdout=subprocess.PIPE).stdout


def source(variable, revision, component, names):
    root = Path(os.environ[variable]).resolve()
    check.assertEqual(run(root, "git", "rev-parse", "HEAD").strip(), revision)
    directory = root / component
    changes = run(root, "git", "status", "--porcelain=v1", "--untracked-files=all",
                  "--ignored", "--", component)
    check.assertEqual(changes, "", f"Dirty pinned component: {changes}")
    for name in names:
        expected = run(root, "git", "rev-parse", f"HEAD:{component}/{name}").strip()
        check.assertEqual(run(directory, "git", "hash-object", name).strip(), expected)
    check.assertEqual({p.name for p in directory.glob("*.go") if not p.name.endswith("_test.go")},
                      set(names) - {"go.mod"})
    return directory


def fixture(capture):
    pages = {}
    root = "/repos/fixture/one/actions/runs"
    def page(path, run_id, attempt, rows):
        pages[path + "?page=1"] = dict(Repo="fixture/one", Run=run_id, Attempt=attempt,
                                       Page=1, Final=True, Rows=rows)
    page(root, 0, 0, [dict(ID=1, Attempts=2, Workflow="w", Created=capture["run_created_at"])])
    grouped = {1: [], 2: []}
    for call in capture["calls"]:
        for row in call["result"]["records"]:
            check.assertEqual((row["repo_id"], row["workflow_id"], row["run_id"]), ("r","w","old"))
            grouped[attempts[row["run_attempt_id"]]].append(dict(
                ID=jobs[row["job_id"]], Status=row["status"], Start=row["started_at"],
                End=row["ended_at"] or "", Runner=row["runner_category"]))
    check.assertEqual(Counter((a,j["ID"]) for a, rows in grouped.items() for j in rows),
                      Counter({(1,"1"):2,(2,"1"):1,(1,"2"):1,(1,"3"):1}))
    for a, rows in grouped.items():
        page(f"{root}/1/attempts/{a}/jobs", 1, a, rows)
    return dict(From=capture["request"]["from_utc"], To=capture["request"]["to_utc"], Pages=pages)


def project(result):
    records = []
    for obs in result["Records"]:
        key, job = obs["Key"], obs["Job"]
        check.assertEqual((obs["Repo"], obs["Workflow"], key["Run"]), ("fixture/one","w",1))
        check.assertEqual(job["ID"], str(key["Job"]))
        attempt, = [k for k,v in attempts.items() if v == key["Attempt"]]
        name, = [k for k,v in jobs.items() if v == job["ID"]]
        row = dict(repo_id="r", workflow_id=obs["Workflow"], run_id="old", run_attempt_id=attempt,
                   job_id=name, started_at=job["Start"], ended_at=job["End"] or None,
                   status=job["Status"], runner_category=job["Runner"])
        records.append((row, obs["DurationReason"]))
    return records


def seconds(row):
    if row["ended_at"] is not None:
        delta = datetime.fromisoformat(row["ended_at"]) - datetime.fromisoformat(row["started_at"])
        check.assertEqual(delta.microseconds, 0)
        return delta.days * 86400 + delta.seconds


def roster(records):
    early = "2026-11-01T00:00:00Z"
    expected = [
        ("first","build",early,"2026-11-01T00:01:01Z","",61),
        ("first","missing",early,None,"",None),
        ("first","reversed",early,None,"invalid_interval",None),
        ("second","build","2026-11-30T23:59:59Z","2026-12-01T00:00:01Z","",2)]
    actual = []
    for row, reason in records:
        check.assertEqual((row["repo_id"],row["workflow_id"],row["run_id"],row["status"],row["runner_category"]),
                          ("r","w","old","completed","linux"))
        actual.append((row["run_attempt_id"],row["job_id"],row["started_at"],row["ended_at"],reason,seconds(row)))
    check.assertCountEqual(actual, expected)


def traversal(result):
    check.assertIs(result["Complete"], False)
    check.assertEqual(result["Reason"], "invalid_interval")


def sync_directory(path):
    fd = os.open(path, os.O_RDONLY | os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def controls(records, result):
    roster(records)
    traversal(result)
    print("PASS synthetic pinned mapping and four-identity roster")
    dropped = [(row, reason) for row, reason in records if row["job_id"] != "missing"]
    check.assertEqual(sum(seconds(row) or 0 for row, _ in dropped), 63)
    with check.assertRaises(AssertionError):
        roster(dropped)
    print("PASS synthetic same-63s dropped-row roster rejection")
    with check.assertRaises(AssertionError):
        traversal(dict(result, Complete=True))
    print("PASS synthetic relabeled-complete rejection")


def captured_controls(capture):
    unique = {}
    for call in capture["calls"]:
        for raw in call["result"]["records"]:
            row = raw.copy()
            key = tuple(row[k] for k in ("repo_id","workflow_id","run_id","run_attempt_id","job_id"))
            reason = ""
            if row["ended_at"] and row["ended_at"] < row["started_at"]:
                row["ended_at"] = None
                reason = "invalid_interval"
            record = row, reason
            check.assertEqual(unique.setdefault(key,record), record)
    invalid = any(reason == "invalid_interval" for _, reason in unique.values())
    controls(list(unique.values()), dict(Complete=not invalid, Reason="invalid_interval" if invalid else ""))


def render(result, records, scope, report, driver_head):
    revision = "58bf6bac6c8b1681f9c119df41ced1bc6f25a820"
    component = "services/wastereport/exactdurationrender"
    directory = source("RENDER_CHECKOUT", revision, component, ["go.mod","render.go"])
    entry = "cmd/render/main.go"
    check.assertEqual(run(directory,"git","hash-object",entry).strip(),
                      run(directory,"git","rev-parse",f"HEAD:{component}/{entry}").strip())
    check.assertEqual(list((directory/"cmd/render").glob("*.go")), [directory/entry])
    # Keep the fixture evidence beside the projection. Renderer accepts only
    # completeness, seconds and priced. Validate identity before erasing it.
    traversal(result)
    roster(records)
    projection = dict(complete=result["Complete"], jobs=[
        dict(seconds=seconds(row), priced=False) for row,_ in records])
    def validate_projection(candidate):
        check.assertIs(candidate["complete"], result["Complete"])
        check.assertEqual(candidate["jobs"], [
            {"seconds": seconds(row), "priced": False} for row, _ in records])
    validate_projection(projection)
    with check.assertRaises(AssertionError):
        validate_projection(dict(projection, complete=True))
    expected = dict(cohort="partial",observed_rows=4,full_cohort_total=None,
                    observed_seconds=63,full_duration_seconds=None,actual_billing=None,
                    timed_among_observed_rows="2/4",priced_among_observed_rows="0/4")
    expected_text = """Cohort: partial
Observed rows: 4
Full cohort total: unknown
Observed seconds: 63
Full duration (seconds): unknown
Actual billing: unknown
Timed among observed rows: 2/4
Priced among observed rows: 0/4
"""
    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp)/"projection.json"
        path.write_text(json.dumps(projection))
        views = {fmt: run(directory,"go","run","./cmd/render",str(path),fmt)
                 for fmt in ("text","json")}
    check.assertEqual(json.loads(views["json"]),expected)
    check.assertEqual(views["text"],expected_text)
    output = Path(os.environ["SYNTHETIC_OUTPUT"])
    output.mkdir(mode=0o700, exist_ok=False)
    def persist(name, payload):
        with (output/name).open("xb") as artifact:
            artifact.write(payload)
            artifact.flush()
            os.fsync(artifact.fileno())

    digests = {}
    for fmt,suffix in [("text","txt"),("json","json")]:
        name = f"synthetic-report.{suffix}"
        persist(name, views[fmt].encode("utf-8"))
        digests[name] = hashlib.sha256((output/name).read_bytes()).hexdigest()
    identities = [dict(**row, seconds=seconds(row), duration_reason=reason or
                       ("missing_end" if row["ended_at"] is None else None))
                  for row, reason in records]
    evidence = dict(kind="synthetic assembly evidence", artifact_sha256=digests,
                    driver_head=driver_head,
                    driver_sha256={name: hashlib.sha256((here/name).read_bytes()).hexdigest()
                                   for name in ("assembly.py", "testdata/reader_fixture.go")},
                    transcript_git_blob=blob, base_revision=base, scope=scope,
                    revisions=dict(reader=reader, accounting=account, renderer=revision),
                    observed_identities=identities, traversal=expected["cohort"],
                    observed_seconds=int(Fraction(report["observed_minutes"]["observed"])*60),
                    retry_seconds=sum(r["seconds"] for r in identities if r["run_attempt_id"]=="second"),
                    full_cohort_total=None, full_window_minutes=report["full_window_minutes"],
                    actual_billing=report["cost"])
    persist("assembly-evidence.json", (json.dumps(evidence, indent=2)+"\n").encode())
    sync_directory(output)
    sync_directory(output.parent)


def acceptance():
    started = time.monotonic()
    transcript = "api/history/transcript.json"
    check.assertEqual(run(main,"git","hash-object",transcript).strip(),blob)
    capture = json.loads((main/transcript).read_text())
    translated = fixture(capture)
    if not any(k in os.environ for k in ("READER_CHECKOUT","ACCOUNT_CHECKOUT","RENDER_CHECKOUT","SYNTHETIC_OUTPUT")):
        captured_controls(capture)
        print("Default fixture controls do not execute the approved reader, accounting or renderer.")
        return
    driver_head = run(main, "git", "rev-parse", "HEAD").strip()
    run(main, "git", "merge-base", "--is-ancestor", base, driver_head)
    reader_dir = source("READER_CHECKOUT",reader,"adapters/ci/wastehistoryfetch",["go.mod","reader.go"])
    account_dir = source("ACCOUNT_CHECKOUT",account,"services/wastereport/selfserveaccount",["go.mod","main.go"])
    result = json.loads(run(reader_dir,"go","run",str(here/"testdata"/"reader_fixture.go"),data=json.dumps(translated)))
    records = project(result)
    controls(records, result)
    scope = {k:capture["request"][k] for k in ("repo_id","from_utc","to_utc")}
    with tempfile.TemporaryDirectory() as tmp:
        h,a = [Path(tmp)/name for name in ("history.json","allocations.json")]
        h.write_text(json.dumps(dict(scope,jobs=[row for row,_ in records],coverage={})))
        a.write_text(json.dumps(dict(scope,jobs=[])))
        report = json.loads(run(account_dir,"go","run",".",str(h),str(a)))
    check.assertEqual({k:report[k] for k in scope},scope)
    check.assertEqual(Fraction(report["observed_minutes"]["observed"])*60,63)
    check.assertEqual((report["measured_jobs"],report["missing_duration_jobs"],report["conflicting_identities"],
                       report["unknown_start_jobs"],report["full_window_minutes"],report["cost"]), (2,2,0,0,None,None))
    check.assertEqual(len(report["incomplete_days"]),30)
    render(result, records, scope, report, driver_head)
    print(f"Synthetic acceptance entry through artifact fsync: {time.monotonic()-started:.3f} seconds")
    print("Synthetic PASS: 5 deliveries, 4 identities, 2 timed, 63 seconds, 2 retry seconds; both negatives rejected.")
    print("Synthetic accounting: unknown full duration and cost. No per-job prices supplied.")


if __name__ == "__main__":
    acceptance()
