# When a full-run outcome is missing

An exact miss count needs an independent list of expected test IDs, a full-run outcome for each ID, and a decision for each ID in each arm. A decision to run B says what the selector intended. Only the full-run evidence says what happened to B.

## Checked-in behavior

Replay validates a nonempty suite inventory with unique IDs, a complete-run flag, and result rows with recognized test IDs and unique observation IDs. It checks that observed test IDs cover the inventory. Each arm must supply one valid run or skip decision per suite ID, including a reason for each skip. Replay validates the full run before it evaluates either arm against the shared observations. [Inventory, observations and decision validation](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/replay/replay.js#L9-L54) · [Evaluation order](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/replay/replay.js#L82-L89)

The shadow helper takes selected IDs and supplied result rows. It records each failed row omitted from selection, including repeated failures and failures marked flaky. The caller supplies complete results. The helper has no independent roster against which to discover an absent B, so an empty list of misses from that join cannot certify coverage. [Shadow helper and caller contract](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/shadow/miss.go#L16-L66)

## Two fictional comparisons, checked by inspection

Fix the expected roster **A, B** independently for each run. Give both comparisons the same explicit choices. Before runs A and skips B (reason: unchanged path). After skips A (reason: unchanged path) and skips B (same reason). Use distinct observation IDs per row, duration 1 ms each, and mark A flaky. In both runs assume the supplied complete flag is true.

| Run | Full-run observations supplied | Before | After |
| --- | --- | --- | --- |
| Control | A failed, B passed | Exactly 0 misses | Exactly 1 miss (A) |
| Incomplete | A failed | 0 known misses, exact count unknown | At least 1 known miss (A), exact count unknown |

1. Cross off each observed ID on a fresh copy of A, B. Both IDs cross off in the control. Only A crosses off in the second run, even though both decision lists cover both IDs.
2. For the control, intersect each arm’s skips with observed failures. Before skips only the passing B. After skips the failing A as well. Flakiness does not remove A. [Per-observation miss accounting](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/replay/replay.js#L62-L78)
3. For the incomplete run, try both possible completions by hand. If B passed, the counts would be 0 and 1. If B failed, they would be 1 and 2. Both completions fit the supplied evidence. Replay rejects this input at the suite-results check before producing a report.

## Design requirement

Keep the missing ID and any already identified skipped failures visible when reporting incomplete evidence. The last table row describes that audit requirement. Replay’s rejection does not produce partial counters. A caller must establish roster provenance for the same run independently of the received rows. Deriving the roster from those rows would remove B from the coverage check itself.

This fictional example establishes only the arithmetic above. Recorded PR history is required for shadow use and savings claims. Pipeline qualification remains unassessed. [D6 and D9](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/docs/decisions.md#made)
