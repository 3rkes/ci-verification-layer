#!/usr/bin/env python3
"""Repo policy check. Standard library only.

Sets two commit statuses on a PR's head commit:
  policy         linked issue, one owner label, folder ownership, no secrets
  lead-approval  a "LEAD-APPROVED <sha>" comment for the current head
                 (dot-1 PRs need "CLAUDE-APPROVED <sha>")
On a push to main it opens an issue when a commit didn't come from a merged PR.
"""
import json
import os
import re
import sys
import urllib.error
import urllib.request

API = os.environ.get("GITHUB_API_URL", "https://api.github.com")
REPO = os.environ["GITHUB_REPOSITORY"]
TOKEN = os.environ["GITHUB_TOKEN"]
EVENT = os.environ["GITHUB_EVENT_NAME"]
with open(os.environ["GITHUB_EVENT_PATH"]) as f:
    PAYLOAD = json.load(f)

SECRET_PATTERNS = [
    re.compile(p)
    for p in (
        r"gh[pousr]_[A-Za-z0-9]{36}",
        r"github_pat_[A-Za-z0-9_]{40,}",
        r"xox[abprs]-[A-Za-z0-9-]{10,}",
        r"AKIA[0-9A-Z]{16}",
        r"-----BEGIN [A-Z ]*PRIVATE KEY-----",
        r"sk-[A-Za-z0-9_-]{32,}",
        r"AIza[0-9A-Za-z_-]{35}",
    )
]


def api(method, path, body=None):
    url = path if path.startswith("http") else f"{API}{path}"
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    req.add_header("Authorization", f"Bearer {TOKEN}")
    req.add_header("Accept", "application/vnd.github+json")
    req.add_header("X-GitHub-Api-Version", "2022-11-28")
    try:
        with urllib.request.urlopen(req) as resp:
            raw = resp.read()
            return json.loads(raw) if raw else None
    except urllib.error.HTTPError as e:
        if e.code == 404:
            return None
        raise


def paged(path):
    out, page = [], 1
    sep = "&" if "?" in path else "?"
    while True:
        batch = api("GET", f"{path}{sep}per_page=100&page={page}") or []
        out.extend(batch)
        if len(batch) < 100:
            return out
        page += 1


def set_status(sha, context, ok, description, pending=False):
    state = "pending" if pending else ("success" if ok else "failure")
    api("POST", f"/repos/{REPO}/statuses/{sha}",
        {"state": state, "context": context, "description": description[:140]})
    print(f"{context}: {state}: {description}")


def load_codeowners():
    rules = []
    with open(".github/CODEOWNERS") as f:
        for line in f:
            m = re.match(r"^(\S+)\s+\S+\s+#\s*(dot-\d)\s*$", line.strip())
            if m:
                rules.append((m.group(1), m.group(2)))
    return rules


def owner_of(path, rules):
    owner = None
    for pat, dot in rules:
        if pat == "*":
            owner = dot
            continue
        p = pat.lstrip("/")
        if p.endswith("/"):
            if path.startswith(p):
                owner = dot
        elif path == p or path.startswith(p + "/"):
            owner = dot
    return owner


def check_pr(number):
    pr = api("GET", f"/repos/{REPO}/pulls/{number}")
    sha = pr["head"]["sha"]
    problems = []

    labels = [l["name"] for l in pr["labels"]]
    owners = [l.split(":", 1)[1] for l in labels if l.startswith("owner:dot-")]
    if len(owners) != 1:
        problems.append(f"needs exactly one owner:dot-N label (has {len(owners)})")
    owner = owners[0] if len(owners) == 1 else None

    body = pr.get("body") or ""
    m = re.search(r"(?i)\b(?:closes|fixes|resolves)\s+#(\d+)", body)
    if not m:
        problems.append("body must say 'Closes #<issue>'")
    else:
        issue = api("GET", f"/repos/{REPO}/issues/{m.group(1)}")
        if not issue or issue.get("pull_request"):
            problems.append(f"#{m.group(1)} is not an issue")
        elif owner:
            ilabels = [l["name"] for l in issue["labels"]]
            if f"owner:{owner}" not in ilabels:
                problems.append(f"issue #{m.group(1)} is not labeled owner:{owner}")

    if pr["base"]["ref"] != "main":
        problems.append("PRs must target main")

    files = paged(f"/repos/{REPO}/pulls/{number}/files")
    if owner and "cross-area-approved" not in labels:
        rules = load_codeowners()
        foreign = [f["filename"] for f in files if owner_of(f["filename"], rules) != owner]
        if foreign:
            problems.append(f"touches files not owned by {owner}: " + ", ".join(foreign[:5]))

    for f in files:
        added = "\n".join(l for l in (f.get("patch") or "").splitlines() if l.startswith("+"))
        if any(p.search(added) for p in SECRET_PATTERNS):
            problems.append(f"possible secret in {f['filename']}")

    set_status(sha, "policy", not problems, "; ".join(problems) or "issue, owner, folders and secret scan OK")

    # The Lead approves everyone's PRs, including Claude's (branch claude/*).
    # The Lead's own PRs (owner dot-1, not from Claude) are approved by Claude.
    from_claude = pr["head"]["ref"].startswith("claude/")
    keyword = "CLAUDE-APPROVED" if owner == "dot-1" and not from_claude else "LEAD-APPROVED"
    approved = False
    for c in paged(f"/repos/{REPO}/issues/{number}/comments"):
        for am in re.finditer(rf"(?m)^\s*{keyword}\s+([0-9a-f]{{7,40}})\b", c.get("body") or ""):
            if sha.startswith(am.group(1)):
                approved = True
    if approved:
        set_status(sha, "lead-approval", True, f"{keyword} for {sha[:7]}")
    else:
        set_status(sha, "lead-approval", False, f"waiting for '{keyword} {sha[:7]}'", pending=True)
    return not problems


def check_push():
    bad = []
    for c in PAYLOAD.get("commits", []):
        if "[bootstrap]" in c["message"]:
            continue
        pulls = api("GET", f"/repos/{REPO}/commits/{c['id']}/pulls") or []
        if not any(p.get("merged_at") for p in pulls):
            bad.append(c["id"])
    if bad:
        api("POST", f"/repos/{REPO}/issues", {
            "title": f"Direct push to main: {bad[0][:7]}",
            "body": "These commits reached main without a merged PR:\n"
                    + "\n".join(f"- {s}" for s in bad)
                    + "\n\nLead: find out who pushed, revert if needed, and remind the team that nobody pushes to main.",
            "labels": ["owner:dot-1", "blocked"],
        })
        print("direct push detected:", bad)
        return False
    print("all pushed commits came from merged PRs")
    return True


if __name__ == "__main__":
    if EVENT in ("pull_request", "pull_request_target"):
        ok = check_pr(PAYLOAD["pull_request"]["number"])
    elif EVENT == "issue_comment":
        ok = check_pr(PAYLOAD["issue"]["number"])
    elif EVENT == "push":
        ok = check_push()
    else:
        ok = True
    sys.exit(0 if ok else 1)
