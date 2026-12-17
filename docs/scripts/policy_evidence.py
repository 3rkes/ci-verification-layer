"""Offline advisory evidence. Run python3 policy_evidence.py < snapshot.json.

See test_policy_evidence.snapshot for the exact schema. Supply expected identity
independently. Only a reviewer who verified provenance, freshness and completeness
outside this program can set those flags. Stdin cannot authenticate itself.
Supply the full set of closing statements, explicit owner and title prefix as
extracted fields, and Policy observations in chronological order (UTC seconds).
An opened event alone does not prove a label was present at creation.
"""
import json
import re
import sys

REPO = "3rkes/ci-verification-layer"
OWNER = r"dot-[1-5]"


def require(ok, field):
    if not ok:
        raise ValueError(field)


def unique(pairs):
    obj = dict(pairs)
    require(len(obj) == len(pairs), "duplicate key")
    return obj


def schema(obj, keys):
    require(type(obj) is dict and set(obj) == set(keys.split()), keys)


def positive(n):
    return type(n) is int and n > 0


def inspect_snapshot(data, report):
    schema(data, "expected observed trusted fresh complete closes issue title_prefix declared pr_labels issue_labels runs")
    for flag in ("trusted", "fresh", "complete"):
        require(data[flag] is True, flag)
    target = data["expected"]
    schema(target, "repo pr branch sha")
    require(target["repo"] == REPO and positive(target["pr"]), "repo/pr")
    require(re.fullmatch("[0-9a-f]{40}", target["sha"]), "sha")
    branch = re.fullmatch(f"({OWNER})/([1-9][0-9]*)-[a-z0-9-]+", target["branch"])
    require(branch, "branch")
    # JSON equality here must distinguish true, 1 and 1.0.
    identity = json.dumps(target, sort_keys=True)

    def bound(value):
        return json.dumps(value, sort_keys=True) == identity

    require(bound(data["observed"]), "observed")
    report["revision"] = target
    issue = data["issue"]
    schema(issue, "repo number")
    require(issue["repo"] == REPO and positive(issue["number"])
            and issue["number"] != target["pr"], "issue")
    require(data["closes"] == [f"Closes #{issue['number']}"], "closes")
    prefix = re.fullmatch(rf"\[({OWNER})\]", data["title_prefix"])
    require(prefix, "title_prefix")
    require(re.fullmatch(OWNER, data["declared"]), "declared")
    owners = {"branch": branch[1], "title": prefix[1], "declared": data["declared"]}
    labels = {}
    for field in ("pr_labels", "issue_labels"):
        values = data[field]
        require(type(values) is list and all(type(v) is str and v.strip() == v
                and v for v in values), field)
        require(len(set(v.casefold() for v in values)) == len(values), field)
        candidates = [v for v in values if v.casefold().startswith("owner")]
        require(len(candidates) == 1 and re.fullmatch("owner:" + OWNER, candidates[0]), field)
        owners[field] = candidates[0][6:]
        labels[field] = values
    report.update(current_labels=labels, owners=owners, linked_issue=issue["number"],
                  branch_issue=int(branch[2]))
    runs = data["runs"]
    require(type(runs) is list and runs, "runs")
    seen = set()
    previous = 0
    observations = []
    for run in runs:
        schema(run, "revision workflow id time opened outcome")
        require(bound(run["revision"]) and run["workflow"] == "Policy", "run binding")
        number = run["id"]
        require(positive(number) and number not in seen, "run id")
        require(positive(run["time"]) and run["time"] > previous, "run order")
        require(type(run["opened"]) is bool and (not seen or not run["opened"]), "opened")
        require(run["outcome"] in ("failure", "success", "cancelled"), "outcome")
        previous = run["time"]
        seen.add(number)
        observations.append({"url": f"https://github.com/{REPO}/actions/runs/{number}",
                             "outcome": run["outcome"]})
    report.update(first_observed=observations[0], latest=observations[-1],
                  failures=[r for r in observations if r["outcome"] == "failure"])
    require(runs[0]["opened"], "opening unconfirmed")
    report["opening"] = observations[0]
    same = len(set(owners.values())) == 1 and int(branch[2]) == issue["number"]
    report["ownership"] = "agreement" if same else "disagreement"


def main():
    report = dict.fromkeys(("ownership", "opening", "first_observed", "latest",
                            "current_labels", "failures"), "unknown")
    report["authority"] = False
    try:
        inspect_snapshot(json.load(sys.stdin, object_pairs_hook=unique), report)
    except json.JSONDecodeError:
        report["reason"] = "invalid JSON"
    except (TypeError, RecursionError, UnicodeError, OverflowError):
        report["reason"] = "invalid evidence"
    except ValueError as error:
        report["reason"] = str(error)[:120]
    print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    main()
