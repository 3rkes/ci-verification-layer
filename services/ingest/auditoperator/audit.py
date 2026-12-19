"""Offline D23 rehearsal. Only the scripts below can supply responses."""
import json
import os
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
START = "2026-11-18T16:55:00Z"
END = "2026-12-18T16:55:00Z"
NOW = 1797612900  # Frozen simulation clock, in Unix seconds.
RESET = NOW + 3600
QUOTA = ("GET", "/rate_limit")
PUBLIC = {"fixture.invalid/alpha", "fixture.invalid/beta"}


def request(repo, page):
    # Typed half-open filter, never serialized into a provider URL.
    return ("GET", f"/repos/{repo}/actions/runs", START, END, page, 100)


def script(repo, case):
    """Yield expected request, status, quota and optional page in lockstep."""
    remaining = {"exact": 15, "reserve": 13, "no-post": 14, "mid-stop": 14}.get(case, 50)
    yield QUOTA, 200, None if case == "pre-unknown" else (61, remaining, RESET), None
    pages = {"six": 6, "truncated": 7, "mid-stop": 2}.get(case, 1)
    total = 0 if case == "empty" else (pages - 1) * 100 + 1
    status = {"redirect": 302, "denied": 403, "throttle": 429, "error": 500}.get(case, 200)
    for page in range(1, pages + 1):
        quota = (61, remaining - page, RESET)
        if case == "unknown":
            quota = None
        if case == "expired":
            quota = (61, remaining - page, NOW)
        rows = [
            dict(id=i, created_at=END if case == "boundary" else START,
                 repository="wrong" if case == "scope" else repo,
                 run_attempt=None if case == "missing" else 2,
                 actor="discard", branch="discard", message="discard")
            for i in range((page - 1) * 100, min(total, page * 100))
        ]
        yield request(repo, page), status, quota, (
            total, None if case == "pagination" else page < pages, rows
        )
        del rows
    yield QUOTA, 500 if case == "post-error" else 200, (61, remaining - pages - 1, RESET), None


CASES = set("""sample exact empty six truncated pagination reserve no-post mid-stop
pre-unknown unknown expired scope boundary missing redirect denied throttle error post-error""".split())


class Stop(Exception):
    pass


class Ledger:
    def __init__(self, responses):
        self.responses = responses
        self.attempts = 0
        self.remaining = None
        self.window = None

    def dispatch(self, operation):
        if self.window:
            limit, reset = self.window
            if reset <= NOW or self.remaining - 1 < (limit + 4) // 5:
                raise Stop("reserve")
        self.attempts += 1
        reply = next(self.responses, None)
        if not reply or reply[0] != operation:
            raise Stop("scope")
        _, status, quota, payload = reply
        previous, self.remaining = self.remaining, None
        if status != 200:
            raise Stop({403: "denied", 429: "throttle", 302: "redirect"}.get(status, "error"))
        if not isinstance(quota, tuple) or len(quota) != 3 or any(type(x) != int for x in quota):
            raise Stop("quota_unknown")
        limit, left, reset = quota
        if (limit <= 0 or not 0 <= left <= limit or reset <= NOW
                or self.window and self.window != (limit, reset)
                or previous is not None and left >= previous):
            raise Stop("quota_unknown")
        self.window, self.remaining = (limit, reset), left
        if left < (limit + 4) // 5:
            raise Stop("reserve")
        return payload


def project(repo, ledger):
    ledger.dispatch(QUOTA)
    pages = (ledger.dispatch(request(repo, page)) for page in range(1, 7))
    inputs = project_pages(repo, pages)
    ledger.dispatch(QUOTA)
    return inputs


def project_pages(repo, pages):
    """Consume each normalized page before permitting the next dispatch."""
    seen = set()
    retries = 0
    expected = None
    for total, more, rows in pages:
        if (type(total) != int or total < 0 or type(more) != bool
                or expected is not None and total != expected
                or len(rows) != min(100, total - len(seen))):
            raise Stop("pagination")
        expected = total
        for row in rows:
            if row["repository"] != repo or not START <= row["created_at"] < END:
                raise Stop("scope")
            if row["id"] in seen:
                raise Stop("pagination")
            seen.add(row["id"])
            attempt = row.get("run_attempt")
            if type(attempt) != int or attempt < 1:
                raise Stop("missing")
            retries += int(attempt > 1)
        rows.clear()
        if more != (len(seen) < total):
            raise Stop("pagination")
        if not more:
            return {"runs": total, "runs_with_retries": retries if total else None}
    raise Stop("truncated")


def create_output(target, *, private=False):
    """Verify the opened directory and create only relative to that descriptor."""
    if (sys.platform != "linux" or os.open not in os.supports_dir_fd
            or not hasattr(os, "O_DIRECTORY") or not hasattr(os, "O_NOFOLLOW")
            or target.name in ("", "..")):
        raise ValueError
    directory = os.open(target.parent, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        info = os.fstat(directory)
        if private and (info.st_uid != os.geteuid() or info.st_mode & 0o077):
            raise ValueError
        # Require a verifiable kernel path for the directory we actually opened.
        parent = Path(f"/proc/self/fd/{directory}").resolve(strict=True)
        if (parent.is_relative_to(ROOT)
                or not os.path.samestat(os.fstat(directory), parent.stat())):
            raise ValueError
        flags = os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW
        fd = os.open(target.name, flags, 0o600, dir_fd=directory)
        return os.fdopen(fd, "w", encoding="ascii")
    finally:
        os.close(directory)


def main(args, transport=script):
    if (len(args) != 4 or args[0] != "--fixture" or args[1] not in CASES):
        print("fixture_required", file=sys.stderr)
        return 2
    try:
        source = Path(args[2])
        if not source.is_file():
            raise ValueError
        with source.open(encoding="ascii") as stream:
            content = stream.read(4097)
        if len(content) > 4096:
            raise ValueError
        candidates = set(content.lower().splitlines())
        if len(candidates) != 1 or not candidates <= PUBLIC:
            raise ValueError
        repo = candidates.pop()
        with create_output(Path(args[3])) as output:
            ledger = Ledger(transport(repo, args[1]))
            try:
                inputs = project(repo, ledger)
                code = "complete" if inputs["runs"] else "empty"
            except Stop as stop:
                code = str(stop)
                inputs = {"runs": None, "runs_with_retries": None}
            result = dict(fixture=True, code=code, complete=code in ("complete", "empty"),
                          attempts=ledger.attempts, quota_known=ledger.remaining is not None,
                          inputs=inputs)
            line = json.dumps(result, sort_keys=True)
            output.write(line + "\n")
        print(line)
        return 0 if result["complete"] else 1
    except (OSError, ValueError, RuntimeError):
        print("invalid_local_input_or_output", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
