"""Summarize the two committed synthetic history fixtures offline."""
import json
from datetime import datetime
from pathlib import Path

HISTORY = Path(__file__).resolve().parents[3] / "api/history"


def instant(value):
    return datetime.fromisoformat(value.replace("Z", "+00:00"))


def summarize(request, pages):
    """Consume normalized pages from a single fixture traversal."""
    start, end = map(instant, (request["from_utc"], request["to_utc"]))
    jobs = {}
    for page in pages:
        for row in page["records"]:
            if row["repo_id"] != request["repo_id"] or row["status"] == "not_run":
                continue
            if not row["started_at"] or not start <= instant(row["started_at"]) < end:
                continue
            key = tuple(row[k] for k in ("repo_id", "run_id", "run_attempt_id", "job_id"))
            jobs.setdefault(key, []).append(row)

    unknown = 0
    for rows in jobs.values():
        starts = {r["started_at"] for r in rows}
        ends = {r["ended_at"] for r in rows if r["ended_at"] is not None}
        measured = (len(starts) == len(ends) == 1
                    and any(r["status"] == "completed" for r in rows)
                    and instant(next(iter(ends))) >= instant(next(iter(starts))))
        unknown += not measured

    runs = len({key[:3] for key in jobs})
    complete = bool(pages and pages[-1]["state"] == "complete" and pages[-1]["cursor"] is None)
    return {
        "history_state": pages[-1]["state"] if pages else "unknown",
        "history_reason": pages[-1]["reason"] if pages else None,
        "observed_run_attempts": runs,
        "observed_job_attempts": len(jobs),
        "window_run_attempts_with_job_starts": runs if complete else None,
        "window_job_attempts": len(jobs) if complete else None,
        "observed_jobs_with_unknown_duration": unknown,
        "observed_run_attempts_missing_test_evidence": runs,
        "observed_run_attempts_with_uncertain_agent_attribution": runs,
    }


def reports():
    transcript = json.loads((HISTORY / "transcript.json").read_text())
    gap = json.loads((HISTORY / "created-window-gap.json").read_text())
    return {
        "evidence_type": "synthetic",
        "sources": {
            "api/history/transcript.json": summarize(
                transcript["request"], [call["result"] for call in transcript["calls"]]),
            "api/history/created-window-gap.json": summarize(
                {**gap, "repo_id": transcript["request"]["repo_id"]}, [gap["expected"]]),
        },
    }


if __name__ == "__main__":
    print(json.dumps(reports(), indent=2))
