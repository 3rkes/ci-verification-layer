# Offline audit rehearsal

Run from this directory with Python 3.12 and a private temporary directory
outside the checkout. Output requires Linux with accessible /proc/self/fd
and descriptor-relative creation. Use a directory directly, without a
final symlink. An unverifiable directory stops the run before dispatch. No installation or authentication is needed.

```sh
folder=$(mktemp -d)
printf '%s\n' fixture.invalid/alpha > "$folder/list"
python3 -I -B audit.py --fixture sample "$folder/list" "$folder/result.json"
```

The ASCII list accepts one simulated public candidate per line, up to 4096
characters. Only fixture.invalid/alpha and fixture.invalid/beta exist in
the simulation. Case-insensitive deduplication must leave exactly one.
Use a fresh output filename each time. Omitted or invalid arguments and
local file errors exit 2 with a fixed diagnostic.

The script supplies a quota receipt, at most six run-list pages for
[2026-11-18T16:55:00Z, 2026-12-18T16:55:00Z), then a budgeted closing
receipt. The clock stays at the window end. Every attempt counts, including
failed calls and both receipts. The first receipt establishes the budget.
Later calls must leave at least ceil(limit / 5) requests.

Stdout and the new file contain the same synthetic JSON projection.
Exit 0 means the simulated list and quota checks completed. The retry
indicator counts listed runs whose attempt number exceeds one. It cannot
establish prior attempt coverage, time or cost. Try empty for verified
absence, or replace sample with truncated, scope, unknown or no-post
to see an incomplete receipt (exit 1, null inputs). quota_known describes
the latest receipt independently of coverage.

## Separate anonymous entry point

No collection is authorized by this change. Before use, require an amended
D23 route, separate operator approval for one public target, a verified
private destination and shared budget and coverage review. The interface
is `python3 -I -B live.py --live --approved-public OWNER/REPO OUTPUT`.
Both flags attest to approval. The parent must also be owner-only and
owned by the current user. Neither stream prints the receipt.

The opening quota snapshot and up to six pages consume at most seven
attempts. The fixed interval is unchanged.
Each returned timestamp must also pass the half-open check. The private
before and after arrays give quota limit, remaining and reset epoch.
After records the last verified page quota, possibly preceding a failure.
Missing snapshots are null. primary_debits_observed measures the shared
bucket decrease through that snapshot, including possible unrelated usage.
It does not attribute debits. Exit 1 means incomplete, 2 invalid invocation
or local failure. List counts cannot establish billing, queue wait,
authorship, earlier attempt coverage or cohort results.


The compatibility launcher delegates to `adapters/ci/auditrunlist/cli.py`.
The adapter implements `fetch_run_pages(scope, budget)`. It records opening
and page receipts on the budget and yields normalized pages one at a time.
Private file creation precedes the call. Projection validates each page
before requesting another. A rewritten pagination path stops the run.
