# When can a nightly miss be attributed?

Offline design review for [#642](https://github.com/3rkes/ci-verification-layer/issues/642). All examples are synthetic.

Count a confirmed skipped failure as soon as the evidence establishes it. Record the causal change only when evidence for that occurrence identifies it uniquely. A resolved culprit alone gives no attribution timestamp.

## Reproduce by inspection

Start with the first two rows of the [expected alert records](../../services/safetynet/alertfixture/expected.jsonl). Both report a confirmed miss for `synthetic/test_total` in run `night-1` at tested revision `A`. Let `A`, `B` and `C` denote 40 repetitions of `a`, `b` and `c` respectively. The [alert fixture](../../services/safetynet/alertfixture/README.md) takes attribution as given. The candidate sets below are additional synthetic assumptions for checking that result.

Hold the other identity fields fixed and compare the run attempts. The [occurrence key](../../services/safetynet/attributionfixture/fixture.cjs) includes the run attempt, so attempts 1 and 2 count as two distinct misses. Redelivery of the identical first observation adds none.

| Case | Evidence supplied for this occurrence | Hand check | Immediate claim |
| --- | --- | --- | --- |
| Direct binding, attempt 1 | A complete, verified causal snapshot binds this failure to `B` alone. | The distinct candidate set `{B}` has one valid SHA. | One confirmed miss, culprit `B`, attribution time unknown. |
| Ambiguous merge window, attempt 2 | Both `B` and `C` merged between the last passing revision and `A`. Both remain plausible and nothing isolates either change. | Even a complete candidate list `{B, C}` has two distinct SHAs. | One confirmed miss, culprit pending, attribution time unknown. |

These results match the resolved and pending rows respectively. The tested revision identifies where the failure was seen. Merge order cannot establish which change caused it. As a further negative check, mark `{B}` incomplete. The attribution fixture returns `pending` even with one listed candidate. The miss remains counted.

## What the clocks can establish

The [24-hour target](../../docs/product.md#4-safety-net) covers both detection and attribution. The [latency fixture](../../services/safetynet/latencyboundsfixture/latencybounds.test.cjs) measures each milestone separately from the same causal change. Neither alert row supplies the change time, observation time or time when attribution was established. Leave both elapsed times unknown. A nightly completion, alert delivery or later review cannot supply the missing attribution milestone.

For a separate arithmetic check, take fixture case `A` from the incomplete-clocks test. In synthetic UTC seconds, the change lies in `[100, 110]` and observation in `[120, 122]`. Observation took between `120 − 110 = 10` and `122 − 100 = 22` seconds. The earliest possible attribution took `(86,400 + 111) − 110 = 86,401` seconds. Detection was within 24 hours and attribution was late. These clocks belong only to that fixture case.

## Evidence still missing

To resolve the ambiguous case, supply occurrence-specific evidence that isolates one causal revision and establishes candidate completeness. To assess timeliness, supply independently supported bounds for that change and each milestone. The fixtures do not demonstrate how those facts were obtained.

Under the [nightly full-suite decision](../../docs/decisions.md#nightly-full-suite), late, missing or incomplete runs leave coverage outstanding. The third alert row therefore has an unknown miss total. Keep both confirmed occurrences visible without claiming a complete nightly count, a measured miss rate or compliance with the 24-hour target.
