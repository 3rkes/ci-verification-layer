# Can the selector detect an omitted changed path?

## Checked-in behavior

At revision `a18b6d0ffb16dc1afcc731ac986bdfc58852d684`, the selection core accepts a path list, test inventory, coverage and import graph. The input carries no independent changed-path roster. Coverage describes which tests observed each file. It does not identify which files changed. [Input contract](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection.go#L24-L34) · [Coverage and graph indexing](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection.go#L75-L98)

The core validates each supplied path and seeds its traversal with each distinct entry. An empty list requests the full suite. A listed path with no direct coverage also requests the full suite. Otherwise the core follows reverse imports, selects tests covering visited files, always includes tests without observed coverage and records a reason for each skip. [Guard and fallback](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection.go#L100-L130) · [Traversal and partition](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection.go#L132-L155) · [Reason strings](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/selection/selection.go#L14-L22)

On the producer side, the CLI instructions compare the named base and head without rename detection or a path filter and check Git's exit status before consuming its output. This catches a reported producer failure. The provisional CLI validates the revision identifiers, limits and validates the byte stream, checks its final NUL and path components, then serializes the supplied names. The versioned API schema separately validates each status/path record and requires both names for a rename. Neither record validation nor successful framing compares the returned set with an independently expected set for the revision pair. [Producer instructions](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/cli/README.md#L8-L24) · [Bounded read](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/cli/main.go#L43-L46) · [CLI request](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/cli/main.go#L81-L108) · [Versioned request](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/api/selection.v1.schema.json#L41-L100)

## Hand-worked fictional change

Define the change before reading any source output. Between fictional revisions A and B, exactly two existing files change: `a.go` and `b.go`. The entire test inventory is `TestA`, `TestB`. Direct coverage is `a.go → TestA` and `b.go → TestB`. Imports is a present, empty map with zero edges. Both tests therefore have observed coverage.

| Case | Supplied paths | Selected | Skipped | FullSuite |
|---|---|---|---|---|
| Complete source | a.go, b.go | TestA, TestB | none | false |
| Source omits the second record | a.go | TestA | TestB | false |
| Guard control: complete source, remove the b.go coverage entry only | a.go, b.go | TestA, TestB | none | true |

To reproduce by inspection, follow the guard with each row's supplied list. In the first two rows each listed file has direct coverage, so the uncovered list stays empty. Mark the covering test for each queued path. With zero import edges the queue gains no paths. In row two, TestB has observed coverage but was never marked, so its skip reason is `outside_changed_coverage_and_reverse_import_closure`. In the control, the guard sees b.go, records it as uncovered and returns early with `changed_file_without_direct_coverage`. The complete row selects the whole inventory through coverage alone.

## Requirement and evidence gap

The product requires a full run for an incomplete diff. Applied to row two, that requires both tests. The inspected core and caller checks supply no independent evidence that would distinguish that row from a genuine one-file change. A caller relying on a roster of uncertain completeness would need to establish that it covers the intended revision pair or retain the full-suite default. The hand calculation establishes only the behavior of the supplied-input boundary. Whether a deployed producer ever returns such a list, and the outcomes of either fictional test, are unverified. [Selection requirements](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/docs/product.md#L21-L33) · [CLI responsibility](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/docs/architecture.md#L11-L17)
