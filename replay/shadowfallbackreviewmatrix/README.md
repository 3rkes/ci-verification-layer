# When a shadow comparison is unavailable

Design review for [#640](https://github.com/3rkes/ci-verification-layer/issues/640). All examples are synthetic. Shadow mode leaves the full suite unchanged.

## What the count means

Report an exact miss total only when the tested revision matches the decision, the prepared inventory matches an independent catalog, and the completed full run accounts for every expected attempt with valid outcomes. A zero requires all of those checks and no missed failures.

If any check fails, mark the comparison **unverified** and report `total: null` (unavailable). Keep a separate lower bound for independently verified missed failures. A lower bound of zero says only that no miss has been established. It cannot certify a clean run.

## Inspect the controls

Use the [run-binding fixture](../../services/shadow/runbindfixture/run-binding.test.cjs) and its [scope notes](../../services/shadow/runbindfixture/README.md). Start each row from a fresh `sample()`. The independent `job` fixes the expected head at 40 copies of `a`. The catalog contains `cart` and `login`. The decision would skip `login`. The ledger expects `cart` attempt 1 and `login` attempts 1 and 2.

| Synthetic case | Change to inspect | Verified misses, lower bound | Exact total | Reason |
|---|---|---:|---:|---|
| Complete retry and redelivery | Append an identical copy of `events[1]` as in the first named test | 1 | 1 | All three expected attempts are present. The duplicate adds no attempt. |
| Missing retry | Remove `events[2]` as in `missing retry` | 1 | `null` | The original failure remains verified. The ledger still requires the retry. |
| Incorrect tested head | Use the final test's `head_sha` case. Set `events[1].outcome` to `passed` and replace `head_sha` on `prepared`, `fullRun` and every event with `foreign`. Leave `job` unchanged. | 0 | `null` | The records agree with each other but belong to the wrong head. None verifies the evaluated decision. |
| Missing prepared inventory | Remove `prepared.aliases` only | 1 | `null` | The catalog and bound failure still establish one miss. The prepared set cannot be checked. |
| Malformed retry outcome | Replace `events[2].outcome` with `unknown` | 1 | `null` | The retry fails outcome validation. The first failure remains bound and valid. |
| Malformed original outcome | Replace `events[1].outcome` with `unknown` | 0 | `null` | The original attempt is unresolved. The passing retry cannot establish its outcome. |

The first three rows follow named fixture controls. The remaining rows are by-inspection variations using the fixture's `inventoryMatches` and event validation conditions. The accepted outcomes here are `passed`, `failed` and `error`.

**Positive hand-check.** In the first row, `cart` passes, skipped `login` fails once and then passes. Four deliveries reduce to three distinct attempt keys. Exactly one skipped attempt failed. Its passing retry does not erase it.

**Negative hand-check.** Remove the retry from the original sample. Two distinct keys remain against three expected. The skipped failure still contributes one verified miss, so report **at least one miss, exact total unavailable**. If the independent catalog or decision binding is itself absent, do not infer skipped membership from the observed events.

## Evidence still missing

The fixture supplies stand-ins for the coordinator, prepared inventory and reporter. It does not prove which tree a real run tested, establish a real replay base and head, or demonstrate an independent full inventory and complete per-attempt outcomes, retries and durations through the production integration. The synthetic `head_sha` check illustrates identity matching only.

Keep incomplete comparisons visible. This review supplies no measured miss rate, savings estimate or readiness evidence. [Product requirements](../../docs/product.md) and [decisions D6, D10, D13 and D15](../../docs/decisions.md) describe the remaining replay and activation constraints.
