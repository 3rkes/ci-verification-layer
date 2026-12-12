"""Inspect public checks and artifact indexes for fixed PRs in the first survey."""
import argparse
from datetime import datetime, timezone
import json
from pathlib import Path
import re

from survey import API, SOURCES, archive_status, get

HERE = Path(__file__).resolve().parent


def inspect(repo, number, fetch=get, probe=archive_status):
    root = API + repo
    pr = fetch(f"{root}/pulls/{number}")
    head = pr["head"]["sha"]
    merge = pr["merge_commit_sha"]
    checks = []
    for sha in dict.fromkeys([head, merge]):
        if sha is None:
            continue
        if not re.fullmatch("[0-9a-f]{40}", sha):
            raise ValueError("unexpected revision")
        page = fetch(f"{root}/commits/{sha}/check-runs?filter=all&per_page=100")
        runs = page["check_runs"]
        checks.append(dict(sha=sha, listed=page["total_count"], inspected=len(runs),
                           with_summary=sum(bool((r.get("output") or {}).get("summary")) for r in runs)))
    page = fetch(root + "/actions/artifacts?per_page=100")
    entries = page["artifacts"]
    revisions = {c["sha"] for c in checks}
    matched = [a for a in entries if (a.get("workflow_run") or {}).get("head_sha") in revisions]
    live = [a for a in matched if a["expired"] is False]
    row = dict(repository=repo, pr=number, captured_utc=datetime.now(timezone.utc).isoformat(),
               base=pr["base"]["sha"], head=head, merge=merge, checks=checks,
               artifact_index_total=page["total_count"], inspected=len(entries),
               matched=len(matched), unexpired_matches=len(live), eligible=0)
    if live:
        artifact_id = int(live[0]["id"])
        row["probed_artifact_id"] = artifact_id
        row["archive_http_status"] = probe(f"{root}/actions/artifacts/{artifact_id}/zip")
    return row


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("snapshot", type=Path)
    args = parser.parse_args()
    samples = json.loads((HERE / "public-survey.json").read_text())
    rows = json.loads(args.snapshot.read_text()) if args.snapshot.exists() else []
    for sample in samples:
        repo = sample["repository"]
        if repo not in SOURCES:
            raise ValueError("unknown source")
        if any(row["repository"] == repo for row in rows):
            continue
        rows.append(inspect(repo, int(sample["pr_range"][1])))
        temp = args.snapshot.with_suffix(".tmp")
        temp.write_text(json.dumps(rows, indent=2) + "\n")
        temp.replace(args.snapshot)
    print("sampled", len(rows), "eligible", sum(r["eligible"] for r in rows))


if __name__ == "__main__":
    main()
