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
UTC window and four-key roster. The #1782 test supplies both in one synthetic invocation.
It does not demonstrate a shared handoff to #1562.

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

## Proposed private envelope for #1810

**Draft, synthetic only, default off.** Awaiting Dot 3 and Dot 5 feedback,
Lead design approval and Claude review. The review above applies to #1560
only. Record both areas' feedback and resolve differences on #1810 or its
PR before acceptance. Require green checks and `CLAUDE-APPROVED <head-sha>`
on the exact head. Shared work requires Lead approval, a merged spec and
separately authorized issues with cross-area-approved PRs. #1811 and #1812
remain independent test-local exercises. Neither defines a shared format.

### Inputs and authority

These are private in-memory records. Every field is required unless marked
`?` (absent or one value). Brackets denote lists preserving duplicates.
`str` means a nonblank, case-sensitive string compared byte for byte.
`utc` means a nonzero UTC instant at whole-second precision. No coercion.

```text
Envelope    {version:uint8, candidate:Candidate, expectation:Expectation,
             traversal:Traversal?, pricing:Pricing?}
Scope       {invocation:str, repository:str, from:utc, until:utc}
Key         {repository:str, run:str, attempt:str, job:str}
Member      {key:Key, start:utc}
Candidate   {scope:Scope, resolutionSeconds:int64, rows:[Row]}
Row         {key:Key, seconds:int64?, class:str?}
Expectation {scope:Scope, roster:[Member], retry:Retry?}
Retry       {scope:Scope, classes:[Class]}
Class       {key:Key, class:str}
Traversal   {scope:Scope, roster:[Member], status:str}
Pricing     {scope:Scope, labels:[Label]}
Label       {key:Key, status:str}
```

Only version 1 and resolutionSeconds 1 are admitted. A trusted synthetic
test harness fixes the request and a fresh invocation token before assembly.
It pins the expectation's members, starts and retry classes independently
from the witness table. Never copy or infer these from the candidate, even
for untimed jobs. The producer supplies observations alone. Separate fixture
records attest traversal and keyed statuses. Admit each input only from
its designated source in that invocation. Matching strings alone cannot
authenticate replayed evidence. Keep the token private and discard it on
return. Nested entries inherit their containing scope.

### Validate before writing any bytes

1. Reject an absent or invalid common input (envelope, candidate or required
   expectation), unsupported version or resolution, or any mismatch between
   request, expectation and candidate on invocation, repository, from or
   until. Require from < until. Require a nonempty trusted roster, each
   start in [from, until), and identical complete key sets in roster and
   rows, including untimed keys. Check repository and every key component.
   Reject missing, extra, duplicate or substituted keys before arithmetic.
   In every list check uniqueness by full key before indexing, even for
   identical entries or different starts. Order is immaterial.
2. Before projecting any source observation into a `Row`, the trusted reader
   checks start presence against the original input, including untimed jobs.
   Bind by full key to the independent trusted start. An absent source start
   is allowed. A supplied start must be a valid `utc` exactly equal to that
   trusted start. Reject the entire input if the check is skipped, presence
   cannot be determined, or the value is invalid or differs. Only then may
   projection discard the source start. Always use the trusted start for
   membership and the checkpoint. Apply the checked duration rules above.
   Missing seconds stay untimed. Reject malformed,
   negative, lossy or overflowing values. With no timed rows observed time
   is unknown. Count all known keys in the denominator.
3. Evaluate each proof separately against the same trusted scope and keys.
   Absence means unavailable. A supplied invalid proof fails its own check
   and yields the same unknown display value. Distinguish absent from
   invalid in test assertions. Reject the entire affected proof on stale
   scope, malformed fields, duplicate, missing or foreign keys, or unsupported
   values. Never repair one proof with another or discard valid siblings.
   - Retry requires one independent class per key and a matching candidate
     class for each, either `original` or `retry`. Missing or changed claims
     invalidate retry alone. Version 1 displays only exact known-roster
     `retry_s`. With complete matching proof, sum all retries only if every
     retry is timed. Any untimed retry leaves `retry_s=?`. Retain any
     measured subset as internal evidence only. Never emit a subtotal field
     or substitute that subset for the exact total. Verified zero requires
     separate, complete proof of an all-original roster or fully timed
     retries summing to zero.
   - Traversal requires status `partial` and exact key **and start** equality
     for every member. Untimed rows cannot establish partial traversal.
   - Pricing requires exactly one explicit `unpriced` label per key, including
     untimed jobs. Only this supports synthetic zero priced out of the known
     count. No absence or unsupported status proves zero.
4. Stage the complete diagnostic privately after validation. Any common
   rejection, checkpoint error or output bound failure leaves zero bytes,
   including no header or newline. Never stream a prefix.

The [#1782 test](../adapters/ci/wastehistoryfetch/november_evidence_test.go)
checks `partial` and `allUnpriced` independently. Its November assertion
requires matching classes for that positive case. Here a class mismatch
leaves timing valid. The [#1562 checkpoint](../services/wastereport/exactdurationrender/typed_evidence.go)
takes scope without invocation and membership without trusted starts.
Check both externally first. For `assessEvidence`, project whole-second
rows with trusted starts and candidate classes (zero enum for missing or
unsupported), and pass independent memberships only for valid retry proof,
otherwise an empty proof. Preserve nil totals as unknown. The checkpoint
cannot establish traversal or label coverage. The earlier November projection
alone still lacks these proofs. #1782 combines synthetic inputs in one test
only, without demonstrating an end-to-end handoff.

### Independent diagnostic witnesses

These hand-written expectations precede any shared implementation. Never
derive them from a producer, renderer, snapshot or actual bytes. Each line
below is one complete independent buffer in the order listed, UTF-8 without
BOM, exactly one ASCII space between fields, no trailing space, one final
LF then EOF. Limit each to 256 bytes including LF. Compare length and every
byte. Use unsigned decimal without padding, literal `?` for unknown and
the exact field order shown. Only the synthetic repository and window below
are displayed. Omit invocation, execution IDs, paths and row contents.

Use invocation `november` in an isolated positive fixture with the four
literal keys, classes and November 2 starts above. Supply 61 and 2 seconds,
absent seconds for missing and reversed, matching partial traversal and
four explicit unpriced labels. For each independent variation bind fresh
inputs together before mutating only the stated fact.

1. Positive match, 63 seconds already includes the 2 retry seconds. Expect
   this same line with source starts absent (bind from trust) or supplied
   exactly as pinned.
2. Omit traversal. Also expect this line for traversal invocation `other`
   or one traversal start shifted by one second.
3. Omit pricing. Also expect this line for pricing until
   `2026-12-02T00:00:00Z`, a repeated label or status `unknown`.
4. Omit both, or combine the two scope faults above.
5. Change only second/build to original in the candidate, or omit retry proof.
   Also expect this line with valid proof in a separate fixture where both
   the independent roster of classes and the candidate classify first/missing
   as a retry. Its absent duration keeps the exact total unknown despite
   the two measured retry seconds from second/build.
6. Use the separate seven-second verified-zero witness above with invocation
   `fresh`, matching original class, and no traversal or pricing proof.

```text
synthetic r [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z) observed_s=63 retry_s=2 timed=2/4 priced=0/4 traversal=partial full_s=? billing=?
synthetic r [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z) observed_s=63 retry_s=2 timed=2/4 priced=0/4 traversal=? full_s=? billing=?
synthetic r [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z) observed_s=63 retry_s=2 timed=2/4 priced=? traversal=partial full_s=? billing=?
synthetic r [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z) observed_s=63 retry_s=2 timed=2/4 priced=? traversal=? full_s=? billing=?
synthetic r [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z) observed_s=63 retry_s=? timed=2/4 priced=0/4 traversal=partial full_s=? billing=?
synthetic r [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z) observed_s=7 retry_s=0 timed=1/1 priced=? traversal=? full_s=? billing=?
```

For candidate invocation `other`, repository `x`, either endpoint shifted
by one second, or a missing trusted start, each expected buffer is `b""`
(empty, immediate EOF), even with intact optional proofs. Expect the same
common rejection if the source start for first/missing differs by one
second within the window, or if source start validation was skipped.

#1477 remains STOP and #1478 remains held. These bytes select no native
JSON or text, binary, public or production API, #283 wire or caller. They
establish no actual pricing, costs, savings, full duration or billing and
authorize no real or recorded data, runs, workflow or service changes.
All existing gates remain in force.
