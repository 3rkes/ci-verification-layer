# Retry attribution at equal observed duration

Offline design control for #686. Field names, units and labels here belong to this exercise. The [handoff proposal](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/docs/waste-evidence-handoff-proposal.md) leaves the wire representation open. The main renderer's [JSON](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/services/wastereport/exactdurationrender/snapshots/november.json) and [text](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/services/wastereport/exactdurationrender/snapshots/november.txt) illustrate observed-row denominators and unknown full totals. Neither contains a retry field. [#655](https://github.com/3rkes/ci-verification-layer/issues/655) and [#667](https://github.com/3rkes/ci-verification-layer/pull/667) supply design and acquisition context only.

## Reproduce from the synthetic ledger

Use repository `fixture/example` and interval [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z). Traversal is partial. Three distinct jobs are in scope. In ledger order their exact durations are 7250 ms, 4750 ms and unmeasured. None has pricing evidence. The first and third are verified first attempts. Vary only the second job's attribution as shown below. A present null explicitly records unavailable evidence. Omission removes the required member from the input object.

| Case | Second job input fragment | Basis for observed retry |
|---|---|---|
| Z | `{"elapsed_ms":4750,"attribution":"first"}` | Both timed jobs verified first attempts |
| U | `{"elapsed_ms":4750,"attribution":null}` | Second timed job could be first or retry |
| R | `{"elapsed_ms":4750,"attribution":"retry"}` | Second timed job verified retry |
| M | `{"elapsed_ms":4750}` | Malformed input, reject before either view |

1. Count the three jobs and two measurements. Sum the measured durations exactly once and divide by 1000. For U, independently compute the possible retry subtotals by assigning the second job first, then retry. For M, the ledger still sums to the same duration even though rendering must fail.
2. Inspect each proposed text artifact against the text oracle below using the ledger alone. Then inspect each proposed JSON artifact independently using the same ledger. Treat duplicate keys, absent required values and unexpected raw job/run/attempt identifiers as failures.
3. Repeat each indicated substitution on one artifact at a time, keeping the other correct. Each mutated artifact must fail its own check.

## Text oracle

For each of Z, U and R require the following exact common lines, then the one case-specific retry line in the table. Scope, endpoint semantics and units must be visible.

```text
Repository: fixture/example
UTC window: [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)
Cohort: partial
Observed rows: 3
Timed among observed rows: 2/3
Priced among observed rows: 0/3
Observed seconds: 12
Full cohort total: unknown
Full duration (seconds): unknown
Actual billing: unknown
```

| Case | Required line | Reject independently |
|---|---|---|
| Z | `Observed retry seconds: 0` | Unknown or absent retry line |
| U | `Observed retry seconds: unknown` | Zero, blank or absent retry line |
| R | `Observed retry seconds: 4.75` | Rounded 5, or full duration reported as 12 |
| M | Nonzero status and empty report stdout in text mode | Any report, including an unknown fallback |

## JSON oracle

Require this object for Z. Compare parsed keys, types and values. For U and R replace only the indicated member. JSON numbers in this vector are exact seconds. Check key presence before comparing with null.

```json
{
  "repository": "fixture/example",
  "start_inclusive_utc": "2026-11-01T00:00:00Z",
  "end_exclusive_utc": "2026-12-01T00:00:00Z",
  "cohort": "partial",
  "observed_rows": 3,
  "timed_among_observed_rows": "2/3",
  "priced_among_observed_rows": "0/3",
  "observed_seconds": 12,
  "observed_retry_seconds": 0,
  "full_cohort_total": null,
  "full_duration_seconds": null,
  "actual_billing": null
}
```

| Case | Required JSON result | Reject independently |
|---|---|---|
| Z | Present numeric zero | Null, false, string "0" or missing key |
| U | `"observed_retry_seconds": null` | Zero, string "unknown" or missing key |
| R | `"observed_retry_seconds": 4.75` | Rounded 5 or numeric full-window totals |
| M | Nonzero status and empty report stdout in JSON mode | Any JSON document, including null or an object missing the retry key |

Partial traversal permits even verified retry values to describe only observed work. The untimed third job counts toward the coverage denominator and supplies no measured seconds. Neither its duration nor any unobserved jobs can be inferred from the subtotal.
