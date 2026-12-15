# An older run can contribute a job to the current window

Issue #684 · Offline design review · All rows are fictional.

Count job executions in `example-fictitious/clockwork-orchard` whose UTC start is at or after `2026-11-01T00:00:00Z` and before `2026-12-01T00:00:00Z`. Parent creation time determines which runs a listing discovers. Job start time determines which executions count. [Merged design #667, discovery and reconciliation](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/adapters/ci/wasteacquisitiondesign/README.md#discovery-and-reconciliation)

## Fixed paper inventory

For the positive control, take the following facts as independent givens. The fictional repository began on October 1, 2026 UTC. A sealed inventory covering its creation through the observation snapshot attests that the table contains every parent created before the window closed and every attempt and job of those parents through the snapshot. All entries survived retention and deletion, and the inventory stayed fixed across both paper traversals. Both parents belong to the named repository. All timestamps below are UTC in 2026.

| Run | Parent created | Attempt | Job | Job start |
|---:|---|---:|---:|---|
| 10 | Oct 12 09:00:00 | 1 | 101 | Oct 12 09:01:00 |
| 10 | Oct 12 09:00:00 | 2 | 102 | Nov 01 00:00:00 |
| 11 | Nov 20 12:00:00 | 1 | 111 | Nov 20 12:01:00 |
| 11 | Nov 20 12:00:00 | 1 | 112 | Dec 01 00:00:00 |

**Positive expectation.** The October partition ends on a page containing run 10. The November partition ends on a page containing run 11. The distinct totals are two parents, three attempts and four jobs. Attempt-specific enumeration gives `10/1 → 101`, `10/2 → 102` and `11/1 → 111, 112`. A separate run-wide recount over both parents must reconcile to those same four identities. Job 101 starts too early. Job 102 starts exactly at the inclusive lower bound, job 111 starts inside, and job 112 starts exactly at the exclusive upper bound. The complete window count for this inventory is **2**, jobs `102` and `111`.

**Negative expectation.** Give collection and recount only the November creation partition. Its terminal page contains run 11. Both traversals can finish every listed page and agree on one parent, one attempt, two jobs and one observed in-window job, `111`. The independent inventory identifies the exact omission, `10/2/102`. The observed subtotal is **1**. Without the inventory, the full-window count is unknown. A terminal page establishes exhaustion of the chosen query. It supplies no lower bound for older eligible parents, evidence that their runs, attempts and jobs survived deletion or expiry, or evidence that membership stayed stable between traversals. An earliest visible run, a retention setting or agreement between two equally restricted listings cannot establish those facts.

## Reader evidence and exact review step

At the reviewed pin, `pages` checks the final marker and the page budget. `ListJobAttempts` accepts `retained` from its caller, discovers runs, walks their numbered attempts, applies the half-open predicate to job start and records `unknown_retention` when retained coverage is unknown. The caller therefore needs independent evidence for that input even when pagination terminates. [Page termination](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/adapters/ci/wastehistoryfetch/reader.go#L154-L164) · [Reader input and traversal](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/adapters/ci/wastehistoryfetch/reader.go#L169-L217) · [Window predicate and retention check](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/adapters/ci/wastehistoryfetch/reader.go#L253-L283)

Review by hand using only this table. First circle job IDs by start time with the parent-created column covered. Expect `{102,111}`. Then uncover creation times, cross out parents created before November 1 and repeat. Expect `{111}`. Subtract the second set from the first and verify the single missing execution belongs to run 10, attempt 2. Mark the first count complete under the stated inventory assumptions and the second partial even with terminal pages.
