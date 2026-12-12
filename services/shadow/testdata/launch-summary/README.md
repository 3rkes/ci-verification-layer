# 14-day shadow summary acceptance fixture

From the repository root run `python3 services/shadow/testdata/launch-summary/check.py`.
This standalone accounting example uses team-authored synthetic evidence for one
repository (`shadow-fixtures/launch-summary`) and one runner (`pytest`).
Each decision selects only the named test. Each report represents an atomic,
complete full suite with trusted run-to-decision, PR and head metadata.
Each receipt delivers the entire report. Result columns are test ID, test attempt,
outcome and flaky classification.

The window includes decisions made from December 1, 2026 at 00:00 UTC up to
but excluding December 15 at 00:00 UTC. Each snapshot includes receipts through
its as-of time, inclusive. PR 104 falls exactly outside the window.

| As of (UTC) | Distinct compared PRs | Miss occurrences | In-window PRs lacking a match |
|---|---|---|---|
| Dec 15 00:00 | 101 (1) | 2 | 102, 103 |
| Dec 15 12:00 | 101, 102 (2) | 3 | 103 |

Hand count by occurrence key below. The fixed repo and runner above apply to
every row. The head column abbreviates the full 40-character SHA in the inputs.

| Decision | Head | Run | Run attempt | Test | Test attempt | Classification |
|---|---|---|---|---|---|---|
| d1 | 1111111 | r1 | 1 | retry | 1 | flaky |
| d1 | 1111111 | r1 | 1 | retry | 2 | flaky |
| d2 | 2222222 | r2 | 1 | ledger | 1 | unknown |

Both flaky failures on PR 101 count even though attempt 3 passes. The second
delivery repeats those same identities. The selected smoke failure contributes
zero misses. The clean d3 comparison belongs to PR 101 again. PR 102 first
qualifies when its late full result arrives at noon, adding one omitted error.
PR 103's report names the wrong head, leaving its comparison outstanding.
