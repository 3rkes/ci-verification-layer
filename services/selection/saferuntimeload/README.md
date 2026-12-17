# When a computed load hides a failing test

Offline design review for #1043. Reviewed main at
`6c9d74bbb6c9a62434dd560ea6d7998ba9441c38` by inspection.
All inputs and outcomes below are fictional.

## Current behavior

[Select and Input](../selection.go) operate on supplied paths, inventory,
coverage and resolved imports. The [core README](../README.md) puts resolution
upstream. Select can establish reachability in that graph. It cannot tell
which name a loader computes, verify revision identity or infer that an
unrecorded dependency is absent.

### Hand trace

Assume one repository, runner and revision with a complete inventory
`{A, B}`. Only M (`plugins/red.ts`) changed. Recorded direct coverage is
M → {A} and L (`loader.ts`) → {B}. During the hypothetical full run B calls L,
which combines `plugins/`, the choice `red` and `.ts` to load M. The coverage
snapshot records only L for B. Hold everything fixed except the resolved edge.

Both graph snapshots contain M and L. M has no dependencies. A covers M,
so there are zero uncovered changes. Both tests appear in coverage, so
`{A, B} − {A, B} = ∅` tests enter through the unobserved-test rule.
Neither full-suite trigger applies.

| Supplied imports | Reverse walk from M | Candidates from coverage | Skips |
| --- | --- | --- | --- |
| Static only, L → ∅ | M, then stop | {A} ∪ ∅ = {A} | B with `SkipOutsideChange` |
| Resolved, L → M | M, then L | {A} ∪ {B} = {A, B} | None |

In both rows `FullSuite` is false, even when all IDs are selected.
The first row records B's reason as
`outside_changed_coverage_and_reverse_import_closure`.

Suppose A passes and B alone fails. Intersect the full-run failures with
the proposed skips. Without the edge, {B} ∩ {B} = {B}, one potential miss
on one failing change. With it, {B} ∩ ∅ = ∅, zero. These are alternative
predictions for the same change. Running both tests for safety would expose
B's failure and must preserve the first prediction's miss in any comparison.
Without independent outcomes the miss count is unknown.

## Evidence gap

[#260](https://github.com/3rkes/ci-verification-layer/issues/260) concerns
proof of graph identity and completeness within a declared scope. Here
both vertices are present and every static import can be accounted for.
A computed load can still fall outside that scope. A missing graph instead
causes an input error in Select. Missing or stale provenance requires a
caller check.

Independent evidence could be an existing, trusted coverage record tying
B's call through L to resolved path M for the same repository, tested
revision, runner, configuration and attempt. Direct B coverage of M alone
would include B but would not identify L as the importer. One positive
observation establishes that load only. Silence cannot rule out other
choices. The second row assumes resolution and describes no new collection.

## Required protection

Before honoring skips, the caller must retain the full suite in customer CI
on unresolved runtime risk, uncertain snapshot identity, low confidence,
any error or a three-second timeout. Discard partial advice on error.
The core supplies advice only and does not detect this risk automatically.
No customer code runs here and no additional access is assumed.

[AGENTS.md](../../../AGENTS.md) and [D6](../../../docs/decisions.md) apply.
This hand calculation supplies no recorded replay or measured savings.
[#44](https://github.com/3rkes/ci-verification-layer/issues/44) remains
required before live shadow use, savings claims or selection logic changes.
