"""Offline benchmark using only the committed synthetic history transcript."""
import json
from datetime import datetime, timedelta
from pathlib import Path
from time import monotonic_ns

SOURCE = Path(__file__).resolve().parents[3] / "api/history/transcript.json"
DAYS = 30
GROUPS = 16


def instant(value):
    return datetime.fromisoformat(value.replace("Z", "+00:00"))


def fixture():
    transcript = json.loads(SOURCE.read_text())
    window = transcript["request"]
    start = instant(window["from_utc"])
    end = instant(window["to_utc"])
    assert end - start == timedelta(days=DAYS)
    templates = [row for call in transcript["calls"] for row in call["result"]["records"]]
    pages = []
    for day in range(DAYS):
        page = []
        for group in range(GROUPS):
            for row in templates:
                copy = dict(row, run_id=f"{day}/{group}/{row['run_id']}")
                offset = start + timedelta(days=day) - instant(row["started_at"]).replace(
                    hour=0, minute=0, second=0)
                for key in ("started_at", "ended_at"):
                    if row[key] is not None:
                        copy[key] = (instant(row[key]) + offset).isoformat().replace("+00:00", "Z")
                page.append(copy)
        assert len(page) <= 100
        pages.append(page)
    return window, pages


def acquire(pages, max_calls, deadline, clock, truncated=False):
    rows = []
    calls = 0
    for page in pages:
        if clock() >= deadline:
            return rows, calls, "timeout"
        if calls >= max_calls:
            return rows, calls, "call_limit"
        calls += 1
        batch = page.copy()
        if clock() >= deadline:
            return rows, calls, "timeout"
        rows.extend(batch)
    return rows, calls, "truncated" if truncated else "complete"


def account(rows, coverage):
    unique = {}
    for row in rows:
        identity = tuple(row[k] for k in ("repo_id", "run_id", "run_attempt_id", "job_id"))
        if identity in unique and unique[identity] != row:
            raise ValueError("fixture contains a non-identical redelivery")
        unique[identity] = row
    seconds = 0
    measured = 0
    for row in unique.values():
        if row["status"] == "completed" and row["ended_at"] is not None:
            duration = (instant(row["ended_at"]) - instant(row["started_at"])).total_seconds()
            if duration >= 0:
                measured += 1
                seconds += int(duration)
    full = coverage == "complete"
    return dict(coverage=coverage, acquired_distinct_jobs=len(unique),
                acquired_unmeasured_jobs=len(unique) - measured,
                measured_subtotal_seconds=seconds if measured or (full and not rows) else None,
                full_window_seconds=seconds if full and measured == len(unique) else None)


def run(window, pages, *, max_calls=30, budget_ns=5_000_000_000,
        truncated=False, clock=monotonic_ns):
    start = clock()
    rows, calls, coverage = acquire(pages, max_calls, start + budget_ns, clock, truncated)
    acquired = clock()
    report = account(rows, coverage)
    computed = clock()
    rendered = json.dumps(dict(evidence="synthetic", from_utc=window["from_utc"],
                               to_utc=window["to_utc"], calls=calls, **report))
    finished = clock()
    return rendered, dict(acquisition=acquired-start, compute=computed-acquired,
                          render=finished-computed, end_to_end=finished-start)


if __name__ == "__main__":
    result, timings = run(*fixture())
    print(result)
    print(json.dumps({"synthetic_elapsed_ns": timings}))
