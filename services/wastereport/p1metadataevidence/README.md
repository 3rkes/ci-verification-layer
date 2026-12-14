# P1 native scope control

Offline, hand-worked design for #689. The expected invocation below is a separate input, fixed before examining the candidate capture. The two native expectation records are local comparison examples. Their spelling does not prescribe a shared wire format.

## Synthetic invocation and capture

| Source | Repository | Start (inclusive UTC) | End (exclusive UTC) |
| --- | --- | --- | --- |
| Expected invocation | fixture/alpha | 2026-11-01T00:00:00.000000001Z | 2026-12-01T00:00:00.000000001Z |
| Candidate capture P | fixture/alpha | 2026-11-01T00:00:00.000000001Z | 2026-12-01T00:00:00.000000001Z |

P has partial traversal and two observed, unpriced first-attempt jobs. Their synthetic execution identities (run, attempt, job) are (10,1,20) and (11,1,21). They start on November 10 and 11 at noon UTC, respectively. Their measured elapsed durations are 1,250,000,000 ns and 750,000,000 ns. Both jobs remain strictly inside every window below. The contributions sum to 2,000,000,000 ns and neither is a retry. Timing covers both jobs and pricing covers neither. Partial traversal leaves the full count and duration unknown.

## Native expectation records for P

Read each artifact directly and check it against its own record. Check the values, units, interval semantics and presence of unknown fields. Raw execution identities must be absent from both views.

Text expectation:

```text
Repository: fixture/alpha
UTC window: [2026-11-01T00:00:00.000000001Z, 2026-12-01T00:00:00.000000001Z)
Traversal: partial
Observed jobs: 2
Timed jobs: 2/2
Priced jobs: 0/2
Observed duration: 2 s
Observed retry duration: 0 s
Full-window jobs: unknown
Full-window duration: unknown
Billing: unknown
```

JSON expectation (compare parsed values, including explicit nulls):

```json
{
  "repository": "fixture/alpha",
  "start_inclusive_utc": "2026-11-01T00:00:00.000000001Z",
  "end_exclusive_utc": "2026-12-01T00:00:00.000000001Z",
  "traversal": "partial",
  "observed_jobs": 2,
  "timed_jobs": 2,
  "priced_jobs": 0,
  "observed_ns": "2000000000",
  "observed_retry_ns": "0",
  "full_window_jobs": null,
  "full_window_ns": null,
  "billing": null
}
```

## Exact manual reproduction

1. Copy the expected invocation row once. For each case below, start with a fresh copy of P, apply only the indicated change to its scope, and retain the two contributions. Sum them independently using integer nanoseconds.
2. Compare the candidate repository and both ordered endpoints to the fixed invocation, at nanosecond precision. Each candidate has a valid repository and increasing UTC bounds. Require all three comparisons to pass before accepting either native artifact.
3. For P, compare text to the text record and JSON to the JSON record separately. For each negative case, expect rejection before rendering, with neither native artifact emitted.

| Case | Candidate change from P | Observed ns | Expected scope result (repo, start, end) | Expected outcome |
| --- | --- | ---: | --- | --- |
| P | None | 2000000000 | equal, equal, equal | accept both matching native records |
| R | Repository becomes fixture/beta | 2000000000 | different, equal, equal | reject |
| S | Start becomes 2026-11-01T00:00:00.000000002Z | 2000000000 | equal, different, equal | reject |
| E | End becomes 2026-12-01T00:00:00.000000002Z | 2000000000 | equal, equal, different | reject |

As an independent artifact check on P, remove the end from the text alone, then repeat from the original records with the JSON end omitted instead. In each trial the affected view fails and its sibling still matches. A missing or altered native value fails even when another artifact supplies the expected value. No sidecar participates in the comparison.

The [handoff proposal at the reviewed main revision](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/docs/waste-evidence-handoff-proposal.md) motivates the exact scope and independent text/JSON checks. [Issue #655](https://github.com/3rkes/ci-verification-layer/issues/655) and [design review #667](https://github.com/3rkes/ci-verification-layer/pull/667) provide context. This exercise establishes expected outcomes for synthetic evidence only.
