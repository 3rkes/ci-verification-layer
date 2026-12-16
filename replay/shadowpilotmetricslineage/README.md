# Shadow-pilot status metric lineage

Design review for [#636](https://github.com/3rkes/ci-verification-layer/issues/636). All examples are synthetic. Shadow mode leaves the full suite running. The three status fields answer separate questions and can have different evidence gaps.

## Evidence for one comparison

Bind the frozen decision to the repository, PR, replay base and head, verified tested tree, runner and independent expected test inventory. Bind each result to that comparison and its exact run and run attempt. Keep test execution attempts distinct within the run attempt. A matching head alone cannot establish any of these joins.

| Status field | Independent evidence | Calculation and limits |
| --- | --- | --- |
| Would run | [Selection decision and skip reasons](../../docs/architecture.md) plus the independently established full inventory | Count distinct selected test IDs once against distinct expected IDs. Verify that every expected ID is selected or has a recorded skip reason. A retry adds no selected ID. An invalid plan or unknown inventory leaves the fraction unknown. |
| Estimated test time saved | Frozen plan plus [per-test durations](../../docs/decisions.md) from the bound full suite | For this estimate, hold the observed execution sequence fixed and sum durations of omitted executions, including retries, once each. Require complete execution coverage and valid durations for all omitted executions. Missing timing leaves the estimate unknown. The [meter fixture](../../services/shadow/meterfixture/README.md) shows why omitted test work can coexist with unchanged wall time and job-minutes. |
| Exact misses | Frozen plan plus independently verified full-suite execution, [attempt results and delivery completeness](../../docs/ci-adapter.md) | Count each distinct failed or errored execution of an omitted test. Keep the original failure even if a retry passes. Count a failed retry separately. A selected failure adds no miss. A complete comparison with no such events establishes zero. Otherwise retain confirmed misses as a lower bound and leave the total unknown. |

Use the full event identity to collapse identical redeliveries. A conflicting delivery leaves the comparison incomplete. Preserve established failures and flag the conflict. Never fill holes in one run attempt with results from another. Check the terminal full-suite proof, all pages and reports, expected IDs and original and retry histories independently of the final job conclusion. A skipped-only test lacks execution proof.

## Hand check with synthetic rows

Assume one verified comparison with decision `D`, run `R`, run attempt `1` and independent inventory `{A, B, C}`. The plan selects `A` and omits `B` and `C` under synthetic rule `unaffected`. The last number in each execution ID is the test attempt. All durations are seconds.

| Execution | Plan | Outcome | Seconds |
| --- | --- | --- | ---: |
| A/1 | selected | failed | 30 |
| B/1 | omitted | failed | 12 |
| B/2 | omitted | errored | 8 |
| B/3 | omitted | passed | 10 |
| C/1 | omitted | passed | 15 |

| Synthetic status row | Would run | Estimated omitted test work | Observed misses | Exact misses |
| --- | --- | --- | --- | --- |
| Complete, all five executions and full delivery verified | 1 of 3 | 45 s | B/1, B/2 | 2 |
| Partial, remove C/1 and its report, retain terminal job metadata | 1 of 3 | unknown | B/1, B/2 | unknown, at least 2 |
| Timing gap only, restore all outcomes and execution proof but remove C/1 duration | 1 of 3 | unknown | B/1, B/2 | 2 |

For the complete row, calculate `12 + 8 + 10 + 15 = 45`. The selected failure contributes neither omitted time nor a miss. The passing retry contributes 10 seconds and leaves both earlier misses intact. Deliver B/1 again with the same identity and payload. All three fields stay unchanged.

For the partial row, compare observed IDs `{A, B}` with expected IDs `{A, B, C}`. The 30 observed omitted seconds cover only B. Reject both a 30-second total and an exact count of two. If only A/1 arrives, no omitted failure has been observed and the exact total is still unknown. The [partial snapshot](../../services/shadow/partialfixture/README.md) and [summary view](../../services/shadow/summaryview/README.md) illustrate this distinction. The timing-only row assumes the missing duration does not invalidate the independently verified outcome records.

## Evidence still missing

These examples supply their own bindings and completeness assumptions. They do not verify a real decision, independent inventory, tested tree, complete original and retry reports, duration coverage or the end-to-end join. No measured savings, miss rate or readiness conclusion follows. [Product acceptance](../../docs/product.md) requires comparison against real full runs. [Decisions D6, D9 and D13](../../docs/decisions.md) retain the recorded-history replay requirement and separate activation approval. This review authorizes no collection, publication or live shadow use.
