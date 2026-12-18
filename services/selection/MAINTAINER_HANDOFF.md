# Selection maintainer handoff

Main baseline [`1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc`](https://github.com/3rkes/ci-verification-layer/tree/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc) for [#1461](https://github.com/3rkes/ci-verification-layer/issues/1461).
The core computes candidates. The HTTP handler accepts an injected selector.
The offline readers, policy fixtures and storage tests do not demonstrate a deployed path from a PR to a runner.

## Trace one decision

1. **Bind the change.** The [HTTP contract](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/httpapi/contract.go) ties `selection.v1` to repository, base and head SHAs, runner and inventory ID. Supply the complete list of exact runner IDs and all changed paths, including both sides of a rename ([tests](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/httpapi/rename_paths_test.go)). Valid syntax cannot prove discovery or diff completeness. If either is uncertain, run the normal full job.
2. **Match the evidence.** The offline [resolver](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/snapshotbind/bind.go) requires one fresh, unrevoked registration for the binding and matching inventory membership. It checks the payload digest, run, attempt and measurement against that registration and rechecks freshness. A successful read supplies rows, not a selection. A missing reader or read error discards even valid bytes and yields `missing_evidence`. Cancellation during the read wins over the error and yields `timeout`. Both return a full suite with no rows or skips ([#1997 tests](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/snapshotbind/reader_error_test.go)). The reader receives a cloned inventory. Overwriting it on success or error leaves the request and registration intact, including the original order on a second resolve ([#1998 tests](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/snapshotbind/reader_isolation_test.go)).
3. **Find affected tests.** [Select](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/selection.go) takes canonical repository-relative paths, inventory, direct file-to-test coverage and resolved importer-to-dependency edges. Upstream must establish scope and revision and supply an explicit empty graph when there are no edges. Walk edges backwards from changed paths through transitive importers. Run their covering tests, direct hits and every test absent from coverage. Empty changes or any changed path without direct coverage force a full suite even if importers have coverage. Discard the result on input error ([core tests](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/selection_test.go)). Static edges cannot establish runtime completeness.
4. **Apply policy.** The [launch cases](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/testdata/launch-safety/README.md) require cart coverage, a recent login failure and an always-run smoke test to survive together. Only the unrelated user test may be skipped. These are synthetic expectations. The core has no failure-history or always-run input. Unresolved mandatory IDs, build configuration, lockfiles, CI changes, unknown coverage or low confidence require the full suite.
5. **Account for every ID.** The core marks exclusions with `SkipOutsideChange`. A [valid partition](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/partition/partition.go) selects at least one test and accounts for each ID exactly once with a rule or score for each skip. The [handler](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/httpapi/handler.go) checks the decision against the request and cutoff. The selector must persist reasons under the decision ID before returning a subset. [Local storage](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/reasonstorefs/store.go) and [persistence failure tests](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/httpapi/persistence_failure_test.go) do not prove production writes. On persistence failure, any other error, invalid or incomplete response, or expiry of the caller’s three seconds starting before preparation, run the normal full suite. Empty fallback lists never mean run zero tests.

## Reproduce offline

From a checkout of the baseline, use [Go 1.23](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/go.mod) with vet, a race-supported platform, cgo and a C compiler. The [Selection README](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/services/selection/README.md) uses local fixtures and requires no customer checkout or service.

```sh
cd services/selection
go vet ./... && go test -race ./...
```

Expect no vet diagnostics and a successful test exit without race reports. For focused output from the same directory use
`go test -v -run '^TestLanguageFixtures$' .` for Go, Python and mixed TypeScript/JavaScript JSON fixtures and
`go test -v -run '^TestResolveReader(ErrorPrecedence|InventoryIsolation)$' ./snapshotbind` for the reader cases above.
The language tests compare direct-only coverage with the import graph against simulated failures and summed test seconds. They expect the fixture-specific counts and zero graph misses on those examples only. The separate Python 3 standard-library recipe in the launch cases runs from the repository root and checks three subsets and five full-suite expectations.

## Inspect existing CI

Open [PR #1998 → Checks](https://github.com/3rkes/ci-verification-layer/pull/1998/checks), choose **selection**, then open the workflow run and its job. Match the PR head SHA to the run head, select the same attempt and verify both conclusions and the individual steps. A different SHA or attempt leaves that result unverified. Do not dispatch or rerun.

For head `587df59c5a5316a976db7dd8bbfb44036bcad2f6`, [run 50202099404, attempt 1](https://github.com/3rkes/ci-verification-layer/actions/runs/50202099404/attempts/1) and its [selection job](https://github.com/3rkes/ci-verification-layer/actions/runs/50202099404/job/154825677373) both concluded `success`. The [workflow](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/.github/workflows/ci-selection.yml) ran the area checks and standalone model fixtures. This result covers that PR and does not establish recorded replay or the tested tree of another revision.

## Measurement status

The [epic record](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/docs/epics/selection.md) reports no independently qualified recorded comparison. Eligible PR count, full-run minutes, comparable selected minutes and failure counts are unknown. Median savings and miss rate are unknown. Fixture seconds cannot measure billed minutes or wall time. Missing evidence cannot count as zero misses.

## Open holds

- [#5](https://github.com/3rkes/ci-verification-layer/issues/5)
- [#6](https://github.com/3rkes/ci-verification-layer/issues/6)
- [#7](https://github.com/3rkes/ci-verification-layer/issues/7)
- [#8](https://github.com/3rkes/ci-verification-layer/issues/8)
- [#9](https://github.com/3rkes/ci-verification-layer/issues/9)
- [#44](https://github.com/3rkes/ci-verification-layer/issues/44)
- [#476](https://github.com/3rkes/ci-verification-layer/issues/476)
- [#512](https://github.com/3rkes/ci-verification-layer/issues/512)
- [#513](https://github.com/3rkes/ci-verification-layer/issues/513)
- [#515](https://github.com/3rkes/ci-verification-layer/issues/515)
- [#671](https://github.com/3rkes/ci-verification-layer/issues/671)
- [#675](https://github.com/3rkes/ci-verification-layer/issues/675)
- [#676](https://github.com/3rkes/ci-verification-layer/issues/676)
- [#1013](https://github.com/3rkes/ci-verification-layer/issues/1013)
- [#1015](https://github.com/3rkes/ci-verification-layer/issues/1015)
- [#1060](https://github.com/3rkes/ci-verification-layer/issues/1060)
- [#1062](https://github.com/3rkes/ci-verification-layer/issues/1062)
- [#1471](https://github.com/3rkes/ci-verification-layer/issues/1471)
- [#1472](https://github.com/3rkes/ci-verification-layer/issues/1472)
- [#1474](https://github.com/3rkes/ci-verification-layer/issues/1474)
- [#1475](https://github.com/3rkes/ci-verification-layer/issues/1475)
- [#1573](https://github.com/3rkes/ci-verification-layer/issues/1573)
- [#1577](https://github.com/3rkes/ci-verification-layer/issues/1577)
- [#1763](https://github.com/3rkes/ci-verification-layer/issues/1763)
- [#1764](https://github.com/3rkes/ci-verification-layer/issues/1764)
- [#1116](https://github.com/3rkes/ci-verification-layer/pull/1116)
- [#1117](https://github.com/3rkes/ci-verification-layer/pull/1117)
- [#1685](https://github.com/3rkes/ci-verification-layer/pull/1685)
- [#1775](https://github.com/3rkes/ci-verification-layer/pull/1775)
- [#1965](https://github.com/3rkes/ci-verification-layer/pull/1965)

## Next three steps

1. Clear the [#44](https://github.com/3rkes/ci-verification-layer/issues/44) hard gate with independent validation of at least 500 recorded PRs across all three launch language groups. Require exact base, head and tested tree, run attempts, independent inventories, outcomes, retries and durations. Private [#236](https://github.com/3rkes/ci-verification-layer/issues/236) work cannot substitute.
2. Audit [#7](https://github.com/3rkes/ci-verification-layer/issues/7) against complete bound diffs and trusted policy history. Require traces showing affected, recent and always-run IDs, persisted reasons for every skip and full-suite decisions on unsafe input, errors and timeout.
3. With both records, compare before and after under [D6](https://github.com/3rkes/ci-verification-layer/blob/1a2ba2b01bc7a918b0b76cfa56c61ae4eb9cd4fc/docs/decisions.md) before changing logic or using shadow mode. Report minutes, PR denominators, every missed failure and all gaps. Require separate owner approval for activation or external reporting and actual partner measurements to assess ≥50% median savings and fewer than one miss per 500 PRs.
