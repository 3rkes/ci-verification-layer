"""Read-only ListJobAttempts v1 over one immutable synthetic HTTP recording."""

from copy import deepcopy
from dataclasses import dataclass, replace
from datetime import datetime, timedelta, timezone
from secrets import token_urlsafe
from urllib.parse import quote
import re


def instant(value):
    if not isinstance(value, str) or not re.fullmatch(
        r"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d{1,6})?Z", value
    ):
        raise ValueError("expected UTC timestamp")
    return datetime.fromisoformat(value[:-1] + "+00:00")


def page(state, reason=None, records=None, cursor=None, resume=None):
    return dict(records=records or [], state=state, reason=reason, cursor=cursor,
                resume_at_utc=resume)


@dataclass(frozen=True)
class Position:
    path: str
    number: str = "1"
    run: str = ""
    workflow: str = ""
    attempt: int = 0
    attempts: int = 0


class FixtureReader:
    """One serial traversal. Create a new reader for an independent listing."""

    def __init__(self, recording, now=None):
        self.fixture = deepcopy(recording)
        self.now = now or (lambda: datetime.now(timezone.utc))
        self.binding = None
        self.positions = {}
        self.cache = {}
        self.inventory = {}
        self.pending = iter(())
        self.visited = set()
        self.calls = self.retries = 0
        self.earliest = None
        self.reason = None
        self.root = "/repos/" + quote(self.fixture["repo_id"], safe="") + "/actions/runs"

    def ListJobAttempts(self, request, cancelled=lambda: False):
        cursor = request.get("cursor")
        invalid = page("unavailable", "invalid_cursor")
        try:
            repo = request["repo_id"]
            start, end = map(instant, (request["from_utc"], request["to_utc"]))
            binding = (repo, request["from_utc"], request["to_utc"])
            if (type(request["version"]) is not int or request["version"] != 1
                    or not repo or repo != self.fixture["repo_id"]
                    or not timedelta() < end-start <= timedelta(days=31)):
                return invalid
            if self.binding is None and cursor is None:
                self.binding = binding
                self.deadline = self.now() + timedelta(minutes=15)
                self.positions[None] = Position(self.root)
                if (self.fixture.get("repository_wide") is not True
                        or self.fixture.get("retention_known") is not True):
                    self.reason = "truncated"
            if binding != self.binding or cursor not in self.positions:
                return invalid
        except (KeyError, ValueError, TypeError):
            return invalid
        if cancelled():
            return page("unavailable", "transient")
        if self.now() >= self.deadline:
            return invalid if cursor is not None else page("partial", "budget")
        self.calls += 1
        if self.calls > 1000:
            return page("partial", "budget")
        if cursor in self.cache:
            return deepcopy(self.cache[cursor])
        try:
            result = self._read(cursor, start, end)
        except (KeyError, ValueError, OverflowError, TypeError, AttributeError):
            result = page("partial", "truncated")
        if result["state"] != "throttled" and result["reason"] != "transient":
            self.cache[cursor] = deepcopy(result)
        return result

    def _throttle(self, cursor):
        return page("throttled", "rate_limit", cursor=cursor,
                    resume=self.earliest.isoformat().replace("+00:00", "Z"))

    def _read(self, cursor, start, end):
        pos = self.positions[cursor]
        key = pos.path + "?page=" + quote(pos.number, safe="")
        if key in self.visited:
            return page("partial", "unstable_listing")
        if self.earliest and self.now() < self.earliest:
            return self._throttle(cursor)
        sequence = self.fixture["GET"].get(key)
        if not sequence:
            return page("partial", "truncated")
        response = sequence.pop(0) if len(sequence) > 1 else sequence[0]
        status = response["status"]
        headers = response.get("headers", {})
        limited = status == 429 or (status == 403 and
                  ("Retry-After" in headers or headers.get("X-RateLimit-Remaining") == "0"))
        if limited or 500 <= status < 600:
            if self.retries >= 2:
                return page("partial", "budget")
            self.retries += 1
            if not limited:
                return page("unavailable", "transient")
            self.earliest = self.now() + timedelta(seconds=max(1, int(headers.get("Retry-After", 1))))
            if "X-RateLimit-Reset" in headers:
                reset = datetime.fromtimestamp(int(headers["X-RateLimit-Reset"]), timezone.utc)
                self.earliest = max(self.earliest, reset)
            if self.earliest >= self.deadline:
                return page("partial", "budget")
            return self._throttle(cursor)
        if status in (401, 403):
            return page("unavailable", "denied")
        if status != 200:
            return page("partial", "truncated")
        self.visited.add(key)
        self.retries = 0
        self.earliest = None
        if response.get("truncated"):
            self.reason = "truncated"
        body = response["body"]
        records = []
        if pos.run:
            jobs = body["jobs"]
            if not isinstance(jobs, list):
                return page("partial", "truncated")
            if len(jobs) > 100:
                self.reason = "truncated"
            for job in jobs[:100]:
                try:
                    row = self._record(pos, job, start, end)
                except (AttributeError, KeyError, TypeError, ValueError):
                    self.reason = "truncated"
                    continue
                if row:
                    records.append(row)
        else:
            runs = body["workflow_runs"]
            if not isinstance(runs, list):
                return page("partial", "truncated")
            if self.fixture.get("filtered") and body.get("total_count", 0) >= 1000:
                self.reason = "truncated"
            for run in runs:
                rid, workflow = identifier(run["id"]), identifier(run["workflow_id"])
                attempts = run["run_attempt"]
                if type(attempts) is not int or attempts < 1:
                    self.reason = "truncated"
                elif rid in self.inventory and self.inventory[rid] != (workflow, attempts):
                    self.reason = "unstable_listing"
                else:
                    self.inventory[rid] = (workflow, attempts)
        # A recorded explicit null marks the end of this particular listing.
        if "next_page" not in response:
            return page("partial", "truncated", records)
        next_page = response["next_page"]
        if next_page is not None:
            next_pos = replace(pos, number=identifier(next_page))
        else:
            if not pos.run:
                self.pending = iter(self.inventory.items())
            if pos.run and pos.attempt < pos.attempts:
                rid, workflow, attempts, attempt = pos.run, pos.workflow, pos.attempts, pos.attempt+1
            else:
                item = next(self.pending, None)
                if item is None:
                    return page("partial" if self.reason else "complete", self.reason, records)
                rid, (workflow, attempts) = item
                attempt = 1
            path = f"{self.root}/{quote(rid, safe='')}/attempts/{attempt}/jobs"
            next_pos = Position(path, run=rid, workflow=workflow, attempt=attempt, attempts=attempts)
        token = token_urlsafe(24)
        self.positions[token] = next_pos
        return page("more", records=records, cursor=token)

    def _record(self, pos, job, start, end):
        seen = job.get("started_at")
        if seen is None and job.get("conclusion") == "skipped":
            return None
        try:
            timestamp = instant(seen)
        except ValueError:
            self.reason = "unknown_start"
            return None
        if not start <= timestamp < end:
            return None
        ended = job.get("completed_at")
        if ended is not None:
            try:
                instant(ended)
            except ValueError:
                ended = None
        statuses = {"completed": "completed", "in_progress": "running", "queued": "pending",
                    "pending": "pending", "waiting": "pending"}
        runner = job.get("runner_category")
        return dict(repo_id=self.binding[0], workflow_id=pos.workflow, run_id=pos.run,
                    run_attempt_id=str(pos.attempt), job_id=identifier(job["id"]),
                    status=statuses.get(job.get("status"), "unknown"), started_at=seen,
                    ended_at=ended, runner_category=runner if runner in
                    ("linux", "macos", "windows") else "unknown")


def identifier(value):
    if type(value) not in (int, str) or not str(value).strip():
        raise ValueError("missing identity")
    return str(value)
