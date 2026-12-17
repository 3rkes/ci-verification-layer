# Which failures were knowable when advice was issued?

Offline inspection for [#1044](https://github.com/3rkes/ci-verification-layer/issues/1044) at [main `6c9d74bbb6c9a62434dd560ea6d7998ba9441c38`](https://github.com/3rkes/ci-verification-layer/tree/6c9d74bbb6c9a62434dd560ea6d7998ba9441c38).

**A prior failure can inform advice only if its evidence was already available to that decision.** An earlier failure timestamp alone cannot establish this. Today's selection inputs cannot prove it.

## Current behavior

- [selection.go](../selection.go) gives `Select` four inputs through `Input` — changed files, inventory, coverage and imports. None carries prior failures. With tests A and B covering only a.go and b.go respectively, only a.go changed and an explicit empty import graph, the affected set is {A}. Both tests have coverage, so there are zero uncovered tests to add. The core selects A and records `SkipOutsideChange` for B in every example below.
- [adapter.go](../../../api/adapter/adapter.go) binds `Decision` to a change, runner, inventory and decision ID. The `Target` search interval and `Results.DeliveryComplete` and `Complete` flags cannot establish when a specific failure first became usable by that decision.
- [miss.go](../../shadow/miss.go) joins selected IDs to supplied full-run results in `ComputeMisses`. Its `TestResult` contains ID, outcome and flaky status. This comparison can expose an omission after the fact. It supplies no prior-history timeline.

## Requirement and missing proof

[Product rules](../../../docs/product.md) require recently failed tests to run. Assume any eligible prior failure here qualifies as recent. No age threshold, training choice, manual override or held [#5 rules](https://github.com/3rkes/ci-verification-layer/issues/5) are defined here.

To reconstruct advice, freeze the decision and its evidence snapshot. Match repository, runner, canonical test and compatible revision lineage. Verify the source run, tested revision and attempt separately from the evaluated run. Establish both **observation** (when the attempt failed) and **availability** (when verified evidence became readable in the decision's input snapshot). A later export with the original execution time proves no arrival order. Evidence must come from a prior run with observation at or before availability and availability provably before the cutoff. A tied clock reading needs independent ordering proof.

## Fictional hand calculations

Keep repo R, Go runner, inventory I, test B, base X, head Y and decision D fixed. Prior run P tested X. Evaluated run E tests Y. All times are minutes on one clock, D at minute 60. Subtract each time from 60. Positive margins mean earlier. Each row is a separate scenario.

| Failure source | Observed margin | Available margin | What D could use |
| --- | --- | --- | --- |
| P, attempt 1 | 60 − 40 = +20 | 60 − 50 = +10 | One prior failure. Required set {A} ∪ {B} = {A,B}. |
| Same P failure, delayed delivery | 60 − 40 = +20 | 60 − 70 = −10 | Zero usable rows. The later record can explain a history gap in evaluation only. Never backfill D or count P as a failure of E. |
| E, attempt 1 | 60 − 65 = −5 | 60 − 68 = −8 | Zero prior rows. E is evaluation evidence only, even if a later reconstruction can see it. |

**Zero usable rows does not establish empty history.** If an independent inventory of expected prior attempts through D contains P and its result is missing, 1 expected − 0 verified = 1 unresolved. Delayed delivery therefore requires full-suite fallback. With complete matching history and P verified passed without earlier failures, 1 expected − 1 verified = 0 unresolved and 0 failures. This obligation adds nothing to {A} in that case. E cannot certify either history state.

Missing scope, uncertain ordering, incomplete history, error, low confidence or a three-second timeout requires the full suite with no skips. Retain the actual advice separately from what should have happened. Shadow always runs the full suite.

**Retry check.** Suppose E retries B at minute 75 and passes. Against the original core selection {A}, B failed while omitted once and passed once, giving 1 + 0 = 1 missed failure. Against actual full-suite advice {A,B}, the same failure is retained but B was included, giving 0 misses. Keep distinct failed attempts even if flaky. A later pass in P likewise cannot erase its original failure. Preserve confirmed misses when evidence is incomplete and leave the total unknown.

These are hand calculations only. [D6](../../../docs/decisions.md) and [#44](https://github.com/3rkes/ci-verification-layer/issues/44) still gate shadow use, savings claims and later selection changes. No replay, activation or change to holds.
