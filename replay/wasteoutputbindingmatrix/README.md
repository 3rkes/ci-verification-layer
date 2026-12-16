# Native waste report scope and retry checklist

Offline design review for [#637](https://github.com/3rkes/ci-verification-layer/issues/637). All examples are synthetic. The proposed text labels and JSON members below define this inspection exercise only. They do not establish a renderer contract or demonstrate live acceptance.

## Fix the evidence before reading either output

Use the [pinned capture](https://github.com/3rkes/ci-verification-layer/blob/10df65b5715004cb46979df7228ded03b88a09a9/api/waste-history/capture.json) and its [normalized November fixture](../../services/wastereport/exactdurationrender/fixtures/november.json). The requested repository is `r`. The UTC interval starts at `2026-11-01T00:00:00Z` inclusive and ends at `2026-12-01T00:00:00Z` exclusive.

The capture records partial traversal with reason `invalid_interval`. Five deliveries include one duplicate of the first build. Count each distinct execution once.

| Run | Attempt | Job | Observed seconds | Priced |
|---|---|---|---:|---|
| old | first | build | 61 | No |
| old | second | build | 2 | No |
| old | first | missing | Unknown | No |
| old | first | reversed | Unknown | No |

Four observed executions include two timed and zero priced. Observed time is `61 + 2 = 63` seconds. The second build contributes `2` observed retry seconds, already included in `63`. Missing and reversed measurements contribute no known duration. Full cohort count, full duration and actual billing remain unknown.

## Inspect the two formats independently

Read the native text alone against the fixed request and ledger. Repeat with the native JSON alone. Require each field once, with the exact value and unit below. JSON counts and seconds are numbers. Quoted values are strings. A sidecar, filename, invocation or companion output cannot supply missing native evidence.

| Check | Expected text line | Expected JSON member |
|---|---|---|
| Repository | `Repository: r` | `"repo": "r"` |
| UTC interval | `UTC window: [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)` | `"start_inclusive": "2026-11-01T00:00:00Z"` and `"end_exclusive": "2026-12-01T00:00:00Z"` |
| Traversal | `Cohort: partial` | `"cohort": "partial"` |
| Observed roster | `Observed rows: 4` | `"observed_rows": 4` |
| Timing coverage | `Timed among observed rows: 2/4` | `"timed_among_observed_rows": "2/4"` |
| Pricing coverage | `Priced among observed rows: 0/4` | `"priced_among_observed_rows": "0/4"` |
| Observed duration | `Observed seconds: 63` | `"observed_seconds": 63` |
| Observed retries | `Observed retry seconds: 2` | `"observed_retry_seconds": 2` |
| Full count | `Full cohort total: unknown` | `"full_cohort_total": null` |
| Full duration | `Full duration (seconds): unknown` | `"full_duration_seconds": null` |
| Billing | `Actual billing: unknown` | `"actual_billing": null` |

The checked-in [text snapshot](../../services/wastereport/exactdurationrender/snapshots/november.txt) and [JSON snapshot](../../services/wastereport/exactdurationrender/snapshots/november.json) supply the accounting rows. Both omit repository, bounds and observed retry seconds. Each therefore has **unmatched scope and missing retry evidence** under this checklist. The [renderer fixture notes](../../services/wastereport/exactdurationrender/README.md) explain the accounting. The separate [evidence examples](../../services/wastereport/p1evidenceexamplevectors/README.md) illustrate explicit scope and retry values.

## Hand-check the controls

For the positive control, read each column above as a proposed complete view. Compare it with the ledger before looking at the other column. For each negative, start again from that positive and change only the indicated field. Leave all accounting values unchanged.

| Synthetic case | Text verdict | JSON verdict | Pair verdict |
|---|---|---|---|
| November values exactly as listed | Pass | Pass | Pass for observed evidence, traversal remains partial |
| Delete the text retry line | Incomplete, retry unknown | Pass | Incomplete |
| Delete the JSON retry member | Pass | Incomplete, retry unknown | Incomplete |
| Change only the text end to `2026-12-02T00:00:00Z` | Unmatched scope | Pass | Reject |
| Change only JSON `end_exclusive` to `"2026-12-02T00:00:00Z"` | Pass | Unmatched scope | Reject |
| Change both repositories to `other` | Unmatched scope | Unmatched scope | Reject even though the views agree |
| Replace both retry values with numeric zero | Incorrect, expected 2 | Incorrect, expected 2 | Reject |

For example, removing the JSON retry member leaves `63` observed seconds and the correct `4`, `2/4`, `0/4` roster. None establishes how many seconds were retries. Record the JSON retry value as unknown even when text shows `2`. A different upper bound likewise breaks the binding to November even when every numeric value matches.

### Explicit zero control

Use the independent [verified first-attempt fixture](../wastetracefield/visible.test.js). Its single completed first attempt took seven seconds. There are no observed retry executions, so the measured retry sum is exactly `0`. This separate control uses the fixture's own native spellings and tests scope and retry only.

Expected text

```text
Repository fixture-a | UTC [2026-11-01, 2026-12-01)
Observed retry seconds: 0
```

Expected JSON

```json
{"repository":"fixture-a","from":"2026-11-01","until":"2026-12-01","retrySeconds":0}
```

Each view independently passes the scope and retry check. Delete the text retry line or JSON `retrySeconds` member and the affected view becomes incomplete. A blank, `null`, or unknown value cannot establish zero. Never transfer this zero to the November `r` ledger.

These controls establish only what a reviewer can verify from synthetic evidence. They establish no complete-window total, actual charge, savings, collection performance or deployment readiness.
