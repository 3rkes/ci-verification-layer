# Private typed evidence for the waste report

This is the review gate for [#1558](https://github.com/3rkes/ci-verification-layer/issues/1558)
and the private, default-off, synthetic checkpoint in
[#1476](https://github.com/3rkes/ci-verification-layer/issues/1476#issuecomment-7807587200).
It defines what a reviewer must be able to prove before relying on a retry subtotal.

## Compare two independent inputs

1. **Candidate observation.** Supply the recognized internal evidence version,
   repository, UTC start and end, traversal completeness and typed execution rows.
   Each row carries the full (repository, run, attempt, job) identity, optional
   exact duration with source unit and resolution, pricing coverage and any
   claimed retry classification. Preserve missing durations and missing labels.
   Keep timestamps with their source resolution where supplied.
2. **Trusted expectation.** Pin the exact repository, half-open UTC window and
   complete roster of known execution keys with an explicit original or retry
   classification for each. Supply these independently of candidate rows.
   Never generate the expectation from the candidate, accept a caller's
   `verified` flag, infer membership from attempt names or parse legacy stdout,
   snapshots or sidecars to recover typed evidence.

Reject unknown versions, absent or mismatched scope, non-UTC or invalid bounds
and rows outside the trusted repository. Require start < end and exact equality
of both bounds to the expectation. For timestamped membership use
`start <= instant < end`. A rejected scope supports no scoped measurement.

Count each execution once. Require complete, unique keys on both sides before
comparing sets, including untimed executions. Reject duplicate observation keys
before summing. Compare classifications by full key regardless of row order.
A missing, duplicate or conflicting proof entry, extra key, substitution or
unsupported classification makes retry time **unknown**. Preserve independently
valid observed time and actual coverage. A complete roster here covers known
rows only and says nothing about whether traversal finished.

Sum present durations exactly. A measured zero counts as timed. An absent
duration contributes neither time nor a timed row. Check nonnegative values
and source resolution before conversion. Reject finer-than-declared values,
lossy conversions and overflow in signed 64-bit scaling, subtraction or addition
for either sum. Never round per job, truncate, wrap or saturate. Sum verified
timed retries as a subset of observed time. Never add that subtotal again.
Require positive evidence for zero. Missing retry proof cannot establish zero.

## Fixed synthetic witnesses

Use the [November observations](../services/wastereport/exactdurationrender/fixtures/november.json)
for repository `r` and window `[2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)`.
Pin the expected classifications independently as shown below. All rows are
unpriced. The key columns are private fixture inputs only.

| Repository | Run | Attempt | Job | Observed seconds | Expected class |
| --- | --- | --- | --- | ---: | --- |
| r | old | first | build | 61 | original |
| r | old | second | build | 2 | retry |
| r | old | first | missing | unknown | original |
| r | old | first | reversed | unknown | original |

**November match.** Expect 63 observed seconds including 2 verified retry
seconds, four known jobs, 2/4 timed and 0/4 priced. Traversal is partial.
Full duration and billing remain unknown.

**Verified zero.** Use a separate literal fixture in the same trusted window.
Its sole observation is `(r, fresh, first, unit)`, 7 seconds, unpriced, original.
Independently supply exactly `(r, fresh, first, unit) → original` as its entire
expected roster. Expect 7 observed seconds, 1/1 timed and known 0 retry seconds.
Removing that proof leaves 7 observed seconds and unknown retry time.

| Named control | Change to exercise independently | Required result |
| --- | --- | --- |
| Missing retry evidence | Remove November retry evidence, retaining durations | 63 observed, retry unknown |
| Same-total reclassification | Claim original for the 2-second build only, keeping the trusted retry unchanged | 63 observed, 2/4 timed, retry unknown |
| Roster integrity | Omit the untimed reversed key from proof, substitute another job at equal count, or duplicate a proof key | Each leaves 63 observed and retry unknown |
| Duplicate observation | Repeat the same full candidate key | Reject double counting |
| Wrong scope | Change repository, shift either endpoint, omit scope, or use equal or reversed bounds | Reject each |
| Start witness | Separate timestamped row exactly at November start | Include |
| End witness | Separate timestamped row exactly at December start | Exclude |
| Unknown version | Supply an unsupported evidence version | Reject |
| Precision mismatch | Claim 1.5 seconds at whole-second source resolution | Reject before conversion |
| Checked arithmetic | Scale signed-64 maximum seconds to milliseconds, or sum maximum and one in the same unit | Reject each overflow |

## Review and holds

Obtain Dot 3 feedback on the input boundary and Dot 5 feedback on the
independent roster and arithmetic. Record unresolved differences before
accepting the interface. Under [D22](decisions.md#d22--start-392-independently-after-closing-408),
review #1476 on its fresh exact head with named synthetic case results from
the approved ordinary hosted Platform workflow and all normal checks and
approvals. A green job alone cannot show which cases ran. No prior work or
approval from #408 carries forward.

Keep the existing renderer and both legacy outputs unchanged. The #283 fixture
wire remains separate. No shared public schema, CLI wiring or native encoding
is selected here. Keep #1476 → #1477 (JSON) → #1478 (text) serial and subject
to their own clearance. Each later formatter must independently match the
oracle without exposing raw IDs, paths, credentials or input rows.

The #1479 opt-in path still requires #1554 on the reviewed draft's exact head
after Lead clearance using already-authorized local Go. Verify default isolation
and the two original role byte streams against independent fixed fixtures,
successful exit and bounded EOF. Ordinary hosted results cannot establish that
opt-in proof. This document authorizes no setup, runs, collection, permissions,
spending, activation, publication, merge or release. #391/#392 readiness,
D14 and #44 remain unchanged.
