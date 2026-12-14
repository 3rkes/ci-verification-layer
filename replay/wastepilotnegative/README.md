# Shadow pilot evidence decision

**Current decision for #591: NO-GO.** The checked-in [D6/D11 decision record](../../docs/decisions.md) reports 600 PRs screened by metadata and zero eligible in that screen. Zero eligible PRs gives no measured miss count. This review supplies neither a completed [#44 comparison](https://github.com/3rkes/ci-verification-layer/issues/44) nor pilot normal-suite or nightly observations. Normal-suite misses, nightly misses and attribution latency are unknown.

## Review by hand

1. Check #44 for a paired baseline/candidate comparison on the same eligible recorded histories across the launch languages. A survey, simulation or green repository CI check cannot satisfy this gate. Retain any newly missed occurrence even if aggregate counts match.
2. Match the normal full-suite inventory and every outcome, including retries, to the decision's PR head and run attempt. Count each verified failed observation whose test would be skipped. Keep its observation ID and flaky label. A missing outcome or identity leaves the total unknown. Report any verified misses as a lower bound. An exact zero requires a complete comparison.
3. Check the independent nightly full suite for the relevant default-branch SHA and link a failure to the causal change. Measure elapsed time from that change to completed detection and attribution. The [product target](../../docs/product.md) is within 24 hours. Missing, late, incomplete or unmatched evidence leaves the safety check outstanding. Record known latency breaches and verified misses even with other evidence outstanding. For a complete nightly with no misses, attribution latency is inapplicable.
4. Record each gate separately. An unmet or unknown gate, a verified miss, or a latency breach yields NO-GO in this conservative pilot review. A complete clean example can satisfy the paper check only. Pilot activation requires separate approval.

## Worked examples (synthetic)

| Case | #44 gate input | Normal full suite | Independent nightly | Hand-worked result |
|---|---|---|---|---|
| Complete | Assume a completed eligible paired comparison with no new misses | Head A, attempt 1, inventory {a,b}. Run a, skip b for unchanged coverage. Both pass. | Complete for A, both pass. | Skipped failures = 0 in each complete comparison. Latency inapplicable. Paper check passes. |
| Missing evidence plus flaky failure | Only the metadata screen above | Head B, attempt 1, inventory {a,b,c}. Run a, skip b and c for unchanged coverage. a passes. Observation b1 fails, retry b2 passes, c has no result. | No matched nightly for B by hour 24. | b1 counts once, labeled flaky. Normal total unknown (at least 1). Nightly misses and latency unknown. NO-GO. |
| Late attribution | Assume paired comparison complete | Complete normal suite for C with zero skipped failures | A matched nightly verifies one skipped failure attributable to change C, made Monday 00:00 UTC. Attribution completes Tuesday 02:00 UTC. | Nightly misses = 1. Elapsed time = 26 h, exceeding the target by 2 h. NO-GO. |

The inputs above are invented for review. Reading the four steps against the three rows reproduces the results without running a suite or replay.
