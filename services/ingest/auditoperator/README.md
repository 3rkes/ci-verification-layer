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

There is no live mode. A pilot requires separate owner approval of the
route and a D23 amendment. These fixtures establish no live findings.
