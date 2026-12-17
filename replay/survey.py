"""Survey public GitHub PR and artifact indexes without retaining their contents."""
import argparse
from datetime import datetime, timezone
import hashlib
import json
from pathlib import Path
import time
from urllib import request, error

SOURCES = {
    "jestjs/jest": "JS/TS", "vitest-dev/vitest": "JS/TS",
    "pytest-dev/pytest": "Python", "pytest-dev/pluggy": "Python",
    "prometheus/prometheus": "Go", "go-git/go-git": "Go",
}
API = "https://api.github.com/repos/"


class NoRedirect(request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


def get(url):
    time.sleep(1)
    req = request.Request(url, headers={"Accept": "application/vnd.github+json",
                                        "User-Agent": "public-history-survey"})
    with request.build_opener(NoRedirect).open(req, timeout=30) as response:
        return json.load(response)


def archive_status(url):
    # Inspect headers only. Never follow a signed download redirect.
    time.sleep(1)
    try:
        with request.build_opener(NoRedirect).open(url, timeout=30) as response:
            return response.status
    except error.HTTPError as exc:
        if exc.code == 429 or exc.headers.get("Retry-After") or exc.headers.get("X-RateLimit-Remaining") == "0":
            raise
        return exc.code


def survey(repo, language, fetch, probe=archive_status):
    root = API + repo
    pulls = root + "/pulls?state=closed&sort=created&direction=desc&per_page=100"
    artifacts = root + "/actions/artifacts?per_page=100"
    row = dict(repository=repo, language=language, pulls_url=pulls,
               artifacts_url=artifacts, captured_utc=datetime.now(timezone.utc).isoformat(),
               eligible=0, surveyed=0, pr_range=None)
    rows = fetch(pulls)
    numbers = {pr["number"] for pr in rows}
    identities = sorted((pr["number"], pr["base"]["sha"], pr["head"]["sha"]) for pr in rows)
    row["revision_digest_sha256"] = hashlib.sha256(json.dumps(identities).encode()).hexdigest()
    heads = {pr["head"]["sha"] for pr in rows}
    row["surveyed"] = len(numbers)
    if numbers:
        row["pr_range"] = [min(numbers), max(numbers)]
    try:
        items = fetch(artifacts)["artifacts"]
    except error.HTTPError as exc:
        row["artifact_index_http_status"] = exc.code
        if exc.code in (403, 429):
            raise
    else:
        row["inspected_artifact_entries"] = len(items)
        row["unexpired_artifact_entries"] = sum(a["expired"] is False for a in items)
        linked = [a for a in items if (a.get("workflow_run") or {}).get("head_sha") in heads]
        row["head_matched_entries"] = len(linked)
        hints = ("junit", "test-result", "test-report", "pytest", "go-test")
        candidates = [a for a in linked if not a["expired"] and
                      any(hint in a["name"].lower() for hint in hints)]
        row["report_name_candidates"] = len(candidates)
        if candidates:
            artifact_id = int(candidates[0]["id"])
            row["sample_archive_http_status"] = probe(root + f"/actions/artifacts/{artifact_id}/zip")
    row["ineligible_reason"] = "No independently verified full per-test report linked to exact PR revisions in inspected indexes"
    return row


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("snapshot", type=Path)
    args = parser.parse_args()
    rows = []
    if args.snapshot.exists():
        rows = json.loads(args.snapshot.read_text())
    for repo, language in SOURCES.items():
        if any(row["repository"] == repo for row in rows):
            continue
        rows.append(survey(repo, language, get))
        temp = args.snapshot.with_suffix(".tmp")
        temp.write_text(json.dumps(rows, indent=2) + "\n")
        temp.replace(args.snapshot)
    print("surveyed", sum(r["surveyed"] for r in rows), "eligible", sum(r["eligible"] for r in rows))


if __name__ == "__main__":
    main()
