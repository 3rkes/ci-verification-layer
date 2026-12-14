# P1 standalone report • failed collection and partial coverage

Manual acceptance worksheet for #771. All identities, times and failures below are invented. Both views illustrate meaning only. Diagnostic wording, keys and transport are illustrative. These examples supply no provider measurements or benchmark result.

## Evidence cards

Use synthetic scope fixture/orchid for the half-open interval from 2026-11-01 00:00 UTC to 2026-12-01 00:00 UTC.

- **A.** The first collection page names fixture/iris. Scope validation rejects the page before any evidence is admitted. The intended roster size and activity are unknown.
- **B.** The first validated page for orchid admits two distinct jobs on November 6. Job J opens at 12:00:04 UTC and ends at 12:00:31 UTC. Job K opens at 12:01:08 UTC and has no end measurement. Neither carries price information. A later page is unavailable, so the roster cannot be closed.

## Candidate views

A • text diagnostic

```text
Collection rejected: repository mismatch.
```

A • JSON diagnostic

```json
{"error":"repository_mismatch"}
```

B • text report

```text
Cohort: partial
Observed rows: 2
Full cohort total: unknown
Observed seconds: 27
Full duration (seconds): unknown
Actual billing: unknown
Timed among observed rows: 1/2
Priced among observed rows: 0/2
```

B • JSON report

```json
{
  "cohort": "partial",
  "observed_rows": 2,
  "full_cohort_total": null,
  "observed_seconds": 27,
  "full_duration_seconds": null,
  "actual_billing": null,
  "timed_among_observed_rows": "1/2",
  "priced_among_observed_rows": "0/2"
}
```

C • misleading candidate pair using card A

```text
Collection rejected: repository mismatch.
Observed rows: 0
Observed seconds: 0
```

```json
{"error":"repository_mismatch","report":{"observed_rows":0,"observed_seconds":0}}
```

## Independent scoring and offline reproduction

From the repository root, run `cat services/wastereport/p1failedcollectionview/README.md`. Use pencil and paper. Cover the candidate views and score the cards first.

1. For A, check the repository binding before counting. The mismatch invalidates the only page. Expect a failure diagnostic and no report summary in either view. Even a partial or empty summary with null fields fails this gate.
2. For B, tally J and K once each. Subtract 4 from 31 for J. Leave K untimed. Expect two observed jobs, 27 observed seconds, one timed job and zero priced jobs out of two. The unavailable page leaves full membership and duration unknown. Billing has no evidence. Expect an explicit partial label and all three unknown quantities in each output (unknown in text, null in JSON).
3. Uncover the six views. Compare text and JSON independently with the expectation for the underlying card. Record A text PASS, A JSON PASS, B text PASS, B JSON PASS, C text FAIL, C JSON FAIL. In C the two numeric zeros assert observations after the scope check rejected the page. The diagnostic does not repair that claim.
4. As a second negative, replace only B's JSON full duration null with 27 and rescore. Expect B JSON FAIL and B text PASS. The 27 seconds account for J alone. Restore null and independently change only the text observed seconds to zero. Expect B text FAIL and B JSON PASS because J supplied a measured interval.
