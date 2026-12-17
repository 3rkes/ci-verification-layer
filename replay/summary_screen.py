"""Screen populated check summaries for recognizable per-test records."""
from collections import Counter
import json
import re
from datetime import datetime, timezone

from check_sample import HERE
from survey import API, SOURCES, get


def signals(body):
    """Discovery signals only; none attest full-suite coverage or trial identity."""
    identity = re.search(r'<testcase\b|\b(?:test_id|nodeid|fullName|assertionResults)\b|\btest_[\w./-]+::\w+|"Test"\s*:', body, re.I)
    outcome = re.search(r'\b(?:pass(?:ed)?|fail(?:ed|ure)?|skipped|error)\b', body, re.I)
    duration = re.search(r'\b(?:duration(?:_ms)?|elapsed)\b|<testcase\b[^>]*\btime=|\d\s*(?:ms|s|seconds?)\b', body, re.I)
    return dict(identity_hint=bool(identity), outcome_hint=bool(outcome),
                duration_hint=bool(duration), all_three=bool(identity and outcome and duration))


def main():
    result = []
    for sample in json.loads((HERE / "check-sample.json").read_text()):
        repo = sample["repository"]
        if repo not in SOURCES:
            raise ValueError("unknown repository")
        for check in sample["checks"]:
            if not check["with_summary"]:
                continue
            sha = check["sha"]
            if not re.fullmatch("[0-9a-f]{40}", sha):
                raise ValueError("invalid revision")
            page = get(f"{API}{repo}/commits/{sha}/check-runs?filter=all&per_page=100")
            ids = []
            counts = Counter()
            for run in page["check_runs"]:
                body = (run.get("output") or {}).get("summary")
                if not body:
                    continue
                if run["head_sha"] != sha or run["id"] in ids:
                    raise ValueError("unexpected check identity")
                ids.append(run["id"])
                counts.update(signals(body))
            if len(ids) != check["with_summary"]:
                raise ValueError("populated summary count changed")
            result.append(dict(repository=repo, pr=sample["pr"], revision=sha,
                               check_ids=sorted(ids), counts={key: int(n) for key, n in counts.items()}))
    print(json.dumps(dict(captured_utc=datetime.now(timezone.utc).isoformat(), revisions=result), indent=2))


if __name__ == "__main__":
    main()
