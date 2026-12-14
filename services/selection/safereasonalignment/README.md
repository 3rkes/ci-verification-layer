# Can an auditor distinguish two skips with the same test name?

At reviewed main `a18b6d0ffb16dc1afcc731ac986bdfc58852d684`, both reason stores retrieve by **decision ID and opaque test ID**. A successful lookup establishes which reason the supplied batch associates with that pair. To attribute it to a revision, the auditor also needs an independently verified decision binding and inventory.

## Checked-in behavior and inspection steps

1. Follow the inventory ID through the reverse-import walk and final partition. The selector selects covered IDs reached by the walk and IDs without observed coverage. For an observed ID left outside the walk it emits that same ID with `outside_changed_coverage_and_reverse_import_closure`. The result carries a reason string. [Input, result and literal](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection.go#L15-L46) · [Walk and production](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection.go#L132-L154)
2. Inspect the HTTP decision. The binding includes version, repository, base and head SHAs, runner and inventory ID. Validation compares the binding with the request, requires a decision ID, and consumes each selected or skipped ID exactly once from the request inventory. It accepts the graph rule `outside_coverage_and_import_graph` without a score, or `model_score` with a score in [0, 1]. The selector literal above differs from this wire rule. These definitions alone establish neither their translation nor the origin of a model score. [Decision fields](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/httpapi/contract.go#L13-L53) · [Validation](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/httpapi/contract.go#L181-L216)
3. Follow a supplied batch into memory. Save checks each supplied omitted ID has one valid reason, rejects duplicates, admits an identical retry and rejects a conflicting retry. Lookup reads the nested map at exactly the two supplied keys. A missing pair returns an error wrapping `ErrFullSuite`. The caller supplies the omitted set, so a valid batch alone cannot establish that the set equals the actual inventory minus the selected tests. [Store contract](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/reasonevidence/store.go#L14-L34) · [Admission and lookup](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/reasonevidence/store.go#L76-L112)
4. Repeat the trace in the local-file store. Save validates the supplied batch, hashes the decision ID for the filename and writes a checksummed record containing the decision and reason map. Lookup checks integrity and the embedded decision, validates the decoded map using its own keys, then delegates the exact test lookup to memory. Neither record format captures repository, revision, runner or inventory. [File key and record](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/reasonstorefs/store.go#L43-L72) · [Read and lookup](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/reasonstorefs/store.go#L123-L146)
5. Inspect the last boundary before the HTTP response. The callback contract requires persistence before returning a subset. The handler invokes the callback, validates its result, falls back for error, invalid data or timeout, and otherwise writes the decision. This path has no independent store acknowledgement. The checked-in persistence exercise uses a fake store. [Callback obligation](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/httpapi/handler.go#L15-L26) · [Response path](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/httpapi/handler.go#L90-L115) · [Fixture store](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/persistfixture/persistence_test.go#L19-L45)

## Hand-worked fictional collision

In fictional repository `demo/unit`, runner `jest`, two tests both display **rejects empty input**. Within each inventory, A has opaque ID `t-7c2` and B has opaque ID `t-95f`. Their display names never enter the lookup. Assume two verified decision envelopes and two successful saves. H0, H1 and H2 stand for distinct exact revisions.

| Decision | Bound revisions and inventory | Selected | Entire omitted batch supplied to Save |
| --- | --- | --- | --- |
| D1 | H0 → H1, I1 = {A, B} | A | B → `outside_coverage_and_import_graph`, score absent |
| D2 | H1 → H2, I2 = {A, B} | B | A → `model_score`, score 0.125 |

To reproduce by inspection, subtract the selected ID from each inventory. Compare that expected map with the supplied batch. Then trace each lookup below through the nested map or decoded file, keeping both keys fixed. The right column is a hand calculation, with no executed observations.

| Lookup in bound decision | Expected for this test | Result by inspection |
| --- | --- | --- |
| D1, t-95f (B) | Omitted at H1 by graph rule | Graph rule, score absent |
| D2, t-7c2 (A) | Omitted at H2 by score | Model score, exactly 0.125 |
| D1, t-7c2 (A) | Selected at H1 | Missing pair, ErrFullSuite |
| D2, t-95f (B) | Selected at H2 | Missing pair, ErrFullSuite |

A display-name join would let B at H1 inherit A’s H2 score. Even the valid D1/B lookup would misattribute B’s rule if presented as evidence for H2. Comparing the requested head to D1’s bound H1 catches that error before lookup.

## Requirements and remaining gaps

For a subset response, require an immutable association from the decision ID to the exact request binding and inventory. Derive the omitted IDs from that inventory and the selected IDs. Confirm their complete reason batch was saved for that decision before releasing the subset. For an audit, first verify the binding, then compare the exact test-local rule and optional score. A missing or ambiguous binding leaves attribution unknown. When making a selection, unavailable evidence requires the full suite.

This review could verify the selector output, HTTP checks and two store implementations separately. It could not verify a running caller that translates the selector rule, saves the complete batch, preserves the revision binding and acknowledges it before returning a subset. The example assumes these inputs solely to exercise the lookup semantics on paper.
