"""Anonymous GitHub adapter. Requires separate approval under amended D23."""
import http.client
import json
import re
import ssl
from datetime import datetime
from urllib.parse import parse_qs, urlencode, urlsplit

from services.ingest.auditoperator import audit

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


def quota_header(headers, field):
    items = headers.get_all("X-RateLimit-" + field, [])
    if not items:
        raise audit.Stop("quota_header_missing")
    if len(items) != 1:
        raise audit.Stop("quota_header_duplicate")
    return items[0]


def receipt(headers):
    resource = quota_header(headers, "Resource")
    if not re.fullmatch("[a-zA-Z0-9_-]+", resource):
        raise audit.Stop("quota_header_malformed")
    if resource != "core":
        raise audit.Stop("quota_non_core")
    values = []
    for field in ("Limit", "Remaining", "Reset"):
        value = quota_header(headers, field)
        if not re.fullmatch("[0-9]{1,12}", value):
            raise audit.Stop("quota_header_malformed")
        values.append(int(value))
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


def fetch_run_pages(scope, budget):
    """Yield normalized pages and record quota receipts through the budget."""
    if not valid(scope):
        raise ValueError
    repo = scope
    budget.begin(0)
    _, opening = get("/rate_limit")
    core = opening["resources"]["core"]
    budget.record((core["limit"], core["remaining"], core["reset"]))
    del opening, core
    path = f"/repos/{repo}/actions/runs"
    for page in range(1, budget.max_pages + 1):
        query = urlencode(dict(created=CREATED, per_page=100, page=page))
        budget.begin(page)
        headers, body = get(path + "?" + query)
        budget.record(receipt(headers))
        total, rows = body["total_count"], body["workflow_runs"]
        if type(total) != int or total < 0 or not isinstance(rows, list) or len(rows) > 100:
            raise audit.Stop("pagination")
        if total > budget.max_pages * 100:
            raise audit.Stop("truncated")
        more = total > page * 100
        check_links(headers, path, page, more)
        normalized = [normalize(row, repo) for row in rows]
        del headers, body, rows
        yield total, more, normalized
        if not more:
            return
