"""Offline advisory evidence. Run python3 policy_evidence.py < snapshot.json.

Input is one UTF-8 JSON object up to 65,536 bytes. The fresh flag covers
the shared snapshot. The complete flag covers Policy history only. Optional
labels_fresh and history_fresh flags can narrow the shared freshness claim.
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
MAX_BYTES = 65536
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
    allowed = ("expected observed trusted fresh complete closes issue title_prefix "
               "declared pr_labels issue_labels runs labels_fresh history_fresh")
    require(type(data) is dict and set(data) <= set(allowed.split()), "schema")
    for flag in ("trusted", "fresh"):
        require(data.get(flag) is True, flag)
    target = data.get("expected")
    schema(target, "repo pr branch sha")
    require(target["repo"] == REPO and positive(target["pr"]), "repo/pr")
    require(re.fullmatch("[0-9a-f]{40}", target["sha"]), "sha")
    branch = re.fullmatch(f"({OWNER})/([1-9][0-9]*)-[a-z0-9-]+", target["branch"])
    require(branch, "branch")
    # JSON equality here must distinguish true, 1 and 1.0.
    identity = json.dumps(target, sort_keys=True)

    def bound(value):
        return json.dumps(value, sort_keys=True) == identity

    require(bound(data.get("observed")), "observed")
    report["revision"] = target
    for name, check, context in (("ownership", ownership, branch),
                                 ("history", history, bound)):
        try:
            check(data, report, context)
        except KeyError as error:
            report[name + "_reason"] = "missing " + error.args[0]
        except (TypeError, RecursionError, OverflowError):
            report[name + "_reason"] = "invalid evidence"
        except ValueError as error:
            report[name + "_reason"] = str(error)[:120]


def ownership(data, report, branch):
    require(data.get("labels_fresh", True) is True, "labels_fresh")
    target = report["revision"]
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
    same = len(set(owners.values())) == 1 and int(branch[2]) == issue["number"]
    report["ownership"] = "agreement" if same else "disagreement"


def history(data, report, bound):
    require(data.get("history_fresh", True) is True, "history_fresh")
    require(data["complete"] is True, "complete")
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
    report.update(history=observations, first_observed=observations[0], latest=observations[-1],
                  failures=[r for r in observations if r["outcome"] == "failure"])
    if runs[0]["opened"]:
        report["opening"] = observations[0]
    else:
        report["opening_reason"] = "opening unconfirmed"


def reject_constant(_):
    raise ValueError("invalid JSON")


def main():
    report = dict.fromkeys(("ownership", "history", "opening", "first_observed", "latest",
                            "current_labels", "failures"), "unknown")
    report["authority"] = False
    report["freshness"] = "author-supplied, unverified"
    try:
        raw = sys.stdin.buffer.read(MAX_BYTES + 1)
        require(isinstance(raw, bytes), "stdin read failed")
        require(len(raw) <= MAX_BYTES, "input too large")
        data = json.loads(raw.decode("utf-8"), object_pairs_hook=unique,
                          parse_constant=reject_constant)
        inspect_snapshot(data, report)
    except OSError:
        report["reason"] = "stdin read failed"
    except json.JSONDecodeError:
        report["reason"] = "invalid JSON"
    except (TypeError, RecursionError, UnicodeError, OverflowError):
        report["reason"] = "invalid evidence"
    except ValueError as error:
        report["reason"] = str(error)[:120]
    print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    main()
