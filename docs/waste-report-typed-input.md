# Private typed evidence for the waste report

This is the review gate for [#1558](https://github.com/3rkes/ci-verification-layer/issues/1558)
and the private, default-off, synthetic checkpoint in
[#1476](https://github.com/3rkes/ci-verification-layer/issues/1476#issuecomment-7807587200).
It defines what a reviewer must be able to prove before relying on a retry subtotal.

## Compare two independent inputs

Dot 3 supplies validated typed observations at the reader boundary. Dot 5
consumes them at the private exact-arithmetic checkpoint. Pin the expectation
from an independent fixture or recount before seeing the candidate rows.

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
of both bounds to the expectation. A rejected scope supports no scoped measurement.

Require an independently trusted UTC execution start for every scoped key.
Include exactly those with `window_start <= execution_start < window_end`.
Without trusted start evidence, flag unresolved membership and withhold the
scoped claim. Never count the row by default or infer its start from its end.
Retain an in-window execution with a missing or invalid end as untimed when
deriving duration from timestamps. Its key still participates in roster proof.

Count each execution once. Require complete, unique keys on both sides before
comparing sets, including untimed executions. Reject duplicate observation keys
before summing. Compare classifications by full key regardless of row order.
A missing, duplicate or conflicting proof entry, extra key, substitution or
unsupported classification makes retry time **unknown**. Preserve independently
valid observed time and actual coverage. A complete roster here covers known
rows only and says nothing about whether traversal finished.

Reject a malformed supplied duration as invalid input. Never round it, replace
it with zero or treat it as missing. Failure of retry proof alone leaves valid
observations intact.

Sum present durations exactly. A measured zero counts as timed. An absent
duration contributes neither time nor a timed row. Check nonnegative values
and source resolution before conversion. Reject finer-than-declared values,
lossy conversions and overflow in signed 64-bit scaling, subtraction or addition
for either sum. Never round per job, truncate, wrap or saturate. Sum verified
timed retries as a subset of observed time. Never add that subtotal again.

With matching proof, the measured retry subtotal covers only timed retries.
Exact retry time for the known roster requires every classified retry to be
timed. If any retry is untimed, retain any measured subtotal but mark exact
retry time unknown. An empty sum with an untimed retry cannot certify zero.
A proven all-original roster establishes zero. A partial traversal cannot
establish a full-window retry total.

## Fixed synthetic witnesses

Use the [November observations](../services/wastereport/exactdurationrender/fixtures/november.json)
for repository `r` and window `[2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)`.
Pin the expected classifications independently as shown below. All rows are
unpriced. Keep these synthetic `r/old` keys separate from the `fixture/one`
reader keys in #283. The projection lacks execution starts. For scoped tests,
independently pin a start of `2026-11-02T00:00:00Z` per key in these examples
unless the witness overrides it. The projection alone cannot prove membership.

| Repository | Run | Attempt | Job | Observed seconds | Expected class |
| --- | --- | --- | --- | ---: | --- |
| r | old | first | build | 61 | original |
| r | old | second | build | 2 | retry |
| r | old | first | missing | unknown | original |
| r | old | first | reversed | unknown | original |

**November match.** The same invocation must independently admit partial
traversal for the November scope and explicit unpriced status for each of
the four keys above. Infer neither fact from the other, missing duration,
missing pricing or retry proof. Withhold each claim until every fact it
depends on is independently admitted and bound to this exact repository,
UTC window and four-key roster. Existing offline fixtures demonstrate
complementary parts only. They do not establish both in one invocation.

Expect 63 observed seconds including 2 verified retry
seconds, four known jobs, 2/4 timed and 0/4 priced. Traversal is partial.
Full duration and billing remain unknown.

**Verified zero.** Use a separate literal fixture in the same trusted window.
Its sole observation is `(r, fresh, first, unit)`, 7 seconds, unpriced, original.
Independently supply exactly `(r, fresh, first, unit) → original` as its entire
expected roster. Expect 7 observed seconds, 1/1 timed and known 0 retry seconds.
Removing that proof leaves 7 observed seconds and unknown retry time.

**Untimed retry.** In a separate fixture retain the 7-second original and add
`(r, fresh, second, unit)` with trusted in-window start and missing end. Pin
both keys independently as original and retry respectively, matching the
candidate. Expect 7 observed seconds, 1/2 timed, no measured retry and unknown
exact retry time. Adding a separately verified 2-second timed retry gives
9 observed seconds and a 2-second measured retry subtotal. Exact retry time
remains unknown.

| Named control | Change to exercise independently | Required result |
| --- | --- | --- |
| Missing retry evidence | Remove November retry evidence, retaining durations | 63 observed, retry unknown |
| Same-total reclassification | Claim original for the 2-second build only, keeping the trusted retry unchanged | 63 observed, 2/4 timed, retry unknown |
| Roster integrity | Omit the untimed reversed key from proof, substitute another job at equal count, or duplicate a proof key | Each leaves 63 observed and retry unknown |
| Duplicate observation | Repeat the same full candidate key | Reject double counting |
| Wrong scope | Change repository, shift either endpoint, omit scope, or use equal or reversed bounds | Reject each |
| Start witness | Separate execution starting exactly at November start | Include |
| End witness | Separate execution starting exactly at December start | Exclude |
| Missing trusted start | Supply only an end and candidate duration | Flag unresolved membership, withhold scoped claim |
| Invalid end | End before trusted in-window start | Retain key as untimed |
| Invalid duration | Supply negative seconds with valid proof | Reject input, never report zero |
| Unknown version | Supply an unsupported evidence version | Reject |
| Precision mismatch | Claim 1.5 seconds at whole-second source resolution | Reject before conversion |
| Checked arithmetic | Scale signed-64 maximum seconds to milliseconds, or sum maximum and one in the same unit | Reject each overflow |

## Review and holds

Dot 3 and Dot 5 reviewed the input boundary, roster and arithmetic.
#1562 covers whole seconds only. Its Platform package success does not
demonstrate individual named cases, finer units, pricing or traversal evidence. Record unresolved differences before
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
