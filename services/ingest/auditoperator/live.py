"""Anonymous operator entry point. Requires separate approval under amended D23."""
import http.client
import json
import re
import ssl
import sys
import time
from datetime import datetime
from pathlib import Path
from urllib.parse import parse_qs, urlencode, urlsplit

if __name__ == "__main__":
    # Isolated Python omits the script directory from its search path.
    sys.path.insert(0, str(Path(__file__).resolve().parent))

import audit

HOST = "api.github.com"
# GitHub's inclusive search range ends one second before the exclusive bound.
CREATED = audit.START + "..2026-12-18T16:54:59Z"
TARGET = re.compile(r"[a-z0-9](?:-?[a-z0-9]){0,38}/[a-z0-9_.-]{1,100}")


def valid(repo):
    return (TARGET.fullmatch(repo) and len(repo.split("/")[0]) <= 39
            and repo.split("/")[1] not in (".", ".."))


def get(path):
    # Direct connection, no URL opener, environment proxy, auth or redirect handler.
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    context.load_default_certs()
    connection = http.client.HTTPSConnection(HOST, context=context, timeout=3)
    try:
        connection.request("GET", path, headers={"User-Agent": "audit-operator"})
        with connection.getresponse() as response:
            if response.status != 200:
                raise audit.Stop({403: "denied", 429: "throttle"}.get(response.status, "error"))
            if response.headers.get("Retry-After") is not None:
                raise audit.Stop("throttle")
            return response.headers, json.loads(read_body(response))
    finally:
        connection.close()


def read_body(response):
    body = response.read(16_777_217)
    if len(body) > 16_777_216 or response.length:
        raise audit.Stop("error")
    return body.decode("utf8")


def receipt(headers):
    if headers.get_all("X-RateLimit-Resource") != ["core"]:
        raise audit.Stop("quota_unknown")
    values = []
    for field in ("Limit", "Remaining", "Reset"):
        items = headers.get_all("X-RateLimit-" + field, [])
        if len(items) != 1 or not re.fullmatch("[0-9]{1,12}", items[0]):
            raise audit.Stop("quota_unknown")
        values.append(int(items[0]))
    return tuple(values)


def check_links(headers, path, page, more):
    following = False
    for link in headers.get_all("Link", []):
        for item in link.split(","):
            match = re.fullmatch(r'<([^>]+)>; rel="(next|prev|first|last)"', item.strip())
            if not match:
                raise audit.Stop("pagination")
            url, relation = match.groups()
            parsed = urlsplit(url)
            query = parse_qs(parsed.query, strict_parsing=True)
            if (parsed.scheme != "https" or parsed.netloc != HOST or parsed.path != path
                    or parsed.fragment or query.get("created") != [CREATED]
                    or query.get("per_page") != ["100"]):
                raise audit.Stop("scope")
            if set(query) != {"created", "per_page", "page"}:
                raise audit.Stop("scope")
            if relation == "next":
                if following or query.get("page") != [str(page + 1)]:
                    raise audit.Stop("pagination")
                following = True
    if following != more:
        raise audit.Stop("pagination")


def normalize(row, repo):
    source = row["repository"]
    stamp = row["created_at"]
    if (source["private"] is not False or source["full_name"].lower() != repo
            or type(row["id"]) is not int or row["id"] <= 0
            or not re.fullmatch(r"[0-9]{4}(-[0-9]{2}){2}T[0-9]{2}(:[0-9]{2}){2}Z", stamp)):
        raise audit.Stop("scope")
    datetime.fromisoformat(stamp)
    return dict(repository=repo, created_at=stamp, id=row["id"],
                run_attempt=row.get("run_attempt"))


class LiveLedger:
    def __init__(self, repo):
        if not valid(repo):
            raise ValueError
        self.repo = repo
        self.attempts = 0
        self.before = self.after = None
        self.stopped = False

    def dispatch(self, operation):
        if self.stopped or self.attempts >= 7:
            raise audit.Stop("budget")
        self.stopped = True
        page = self.attempts
        path = "/rate_limit"
        if page:
            if operation != audit.request(self.repo, page):
                raise audit.Stop("scope")
            limit, left, reset = self.after or self.before
            if reset <= time.time() or left - 1 < (limit + 4) // 5:
                raise audit.Stop("reserve")
            path = f"/repos/{self.repo}/actions/runs"
            path += "?" + urlencode(dict(created=CREATED, per_page=100, page=page))
        elif operation != audit.QUOTA:
            raise audit.Stop("scope")

        self.attempts += 1
        try:
            headers, body = get(path)
            if page:
                quota = receipt(headers)
                if quota[0] != limit or quota[2] != reset or quota[1] >= left:
                    raise audit.Stop("quota_unknown")
            else:
                core = body["resources"]["core"]
                quota = core["limit"], core["remaining"], core["reset"]
            limit, left, reset = quota
            now = time.time()
            if (any(type(n) != int for n in quota) or limit <= 0
                    or not 0 <= left <= limit or not now < reset <= now + 3600):
                raise audit.Stop("quota_unknown")
            if page:
                self.after = quota
            else:
                self.before = quota
            if left < (limit + 4) // 5:
                raise audit.Stop("reserve")
            result = None
            if page:
                total, rows = body["total_count"], body["workflow_runs"]
                if type(total) != int or total < 0 or not isinstance(rows, list) or len(rows) > 100:
                    raise audit.Stop("pagination")
                if total > 600:
                    raise audit.Stop("truncated")
                more = total > page * 100
                check_links(headers, path.split("?")[0], page, more)
                result = total, more, [normalize(row, self.repo) for row in rows]
            self.stopped = False
            return result
        except audit.Stop:
            raise
        except Exception:
            # Never propagate provider text, parser details or socket diagnostics.
            raise audit.Stop("error") from None


def main(args):
    if len(args) != 4 or args[:2] != ["--live", "--approved-public"]:
        return 2
    try:
        if not args[2].isascii():
            return 2
        repo = args[2].lower()
        ledger = LiveLedger(repo)
        with audit.create_output(Path(args[3]), private=True) as output:
            try:
                inputs = audit.project(repo, ledger, closing_request=False)
                code = "complete" if inputs["runs"] else "empty"
            except audit.Stop as stop:
                inputs = dict(runs=None, runs_with_retries=None)
                code = str(stop)
            complete = code in ("empty", "complete")
            # A shared bucket delta can include other clients.
            debits = ledger.before[1] - ledger.after[1] if ledger.after else None
            print(json.dumps(dict(code=code, complete=complete, inputs=inputs,
                                  attempts=ledger.attempts, primary_debits_observed=debits,
                                  before=ledger.before, after=ledger.after)), file=output)
        return 0 if complete else 1
    except (OSError, RuntimeError, ValueError):
        return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
