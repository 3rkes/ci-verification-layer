# Standalone waste report maintainer handoff

Source snapshot [2f238979cdbde1c8d33ec63f52e60026c75e9fe7](https://github.com/3rkes/ci-verification-layer/commit/2f238979cdbde1c8d33ec63f52e60026c75e9fe7) on main for [#1456](https://github.com/3rkes/ci-verification-layer/issues/1456). See the [daily note from #1493](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/docs/epics/waste-report.md) for project status. Real 30-day accuracy and delivery under 15 minutes remain unverified.

## Reproduce offline

These are instructions for a future local check. No commands below were run for this handoff. Start in a full checkout at the snapshot with Bash and an existing Go 1.23 toolchain. Keep the repository layout intact for relative fixture paths. Each directory is a separate standard-library module.

```bash
(
  set -e
  export GOENV=off GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOTELEMETRY=off
  cd services/wastereport
  for module in selfserveoutput selfservequality selfserveaccount retryreconcile exactdurationrender evidenceframe
  do
    (cd "$module" && go test -count=1 -v ./...)
  done
  (cd selfserveoutput
   go run . --case partial_rates --format text --include-model
   go run . --case partial_rates --format json --include-model
   go run . --case created_window_gap --format json)
  (cd selfservequality && go run .)
  (cd selfserveaccount && go run . fixtures/history.json fixtures/allocations.json)
  (cd exactdurationrender
   go run ./cmd/render fixtures/november.json text
   go run ./cmd/render fixtures/november.json json)
)
```

Expect exit zero and passing test packages. The programs exercise separate synthetic inputs. Compare each output against its own fixture.

## Inspect the report

1. **Start with the views.** [runWithCases](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/selfserveoutput/main.go) selects the fixture, calls build and emits text or JSON. [TestFixtures](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/selfserveoutput/main_test.go) checks both. In partial_rates expect 50 observed job minutes, 20 priced minutes and 60 modeled cents in each view. [withTotals](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/selfserveoutput/totals.go) multiplies only priced minutes by synthetic rates when requested. Omit `--include-model` to suppress the estimate. Actual billing, avoidable work and realized savings remain unknown.
2. **Check membership before totals.** The [coverage report](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/selfservequality/report.go) groups by repository, run, attempt and job. Use job start in UTC `[start, end)`. A run-created listing can miss an older parent's retry. Expect partial history and unknown minutes for created_window_gap. [Coverage tests](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/selfservequality/report_test.go) show why incomplete identities or unresolved starts prevent a certified denominator. A proven empty window permits zero.
3. **Reconcile time.** In the [accounting fixture](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/selfserveaccount/main.go), count duplicate deliveries once, parallel jobs separately and an in-window retry through its end. Expect [19/2 observed job minutes](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/selfserveaccount/main_test.go) with unknown full duration. [Reconcile](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/retryreconcile/reconcile.go) requires unique canonical rows. Verified retry minutes are a subset of measured time. Never add them again. Unknown attribution on even a measured zero leaves only a lower bound for retries. [DisplayCoverage](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/retryreconcile/coverage.go) requires complete traversal, a complete roster and every job timed for full duration. Full retry time also requires exact attribution. Check the [retry](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/retryreconcile/reconcile_test.go) and [coverage](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/retryreconcile/coverage_test.go) tests.
4. **Compare formats.** The [renderer command](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/exactdurationrender/cmd/render/main.go) sends a projection to [Render](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/exactdurationrender/render.go). Compare both views with the [snapshot tests](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/exactdurationrender/render_test.go). November should show partial traversal, two timed of four observed and none priced. A pricing flag on an untimed row adds no coverage. The [November fixture](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/exactdurationrender/fixtures/november.json) includes repository, window, run, attempt and job metadata. The legacy projection reads only `Complete` and each job’s `Seconds` and `Priced`. Neither view emits verified repository and UTC window scope or an exact retry subtotal.

## Inspect existing evidence read-only

In [Platform Actions](https://github.com/3rkes/ci-verification-layer/actions/workflows/ci-platform.yml), open an existing run for the intended event and revision. Match the full SHA and attempt, then the [platform job](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/.github/workflows/ci-platform.yml#L12-L27) and its conclusion. Check the checkout step for the actual tested commit. A PR merge commit can differ from the PR head. Record both separately with the job permalink. Inspect [module discovery](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/.github/scripts/run-area-tests.sh) and the package result. Package success alone cannot establish a named test ran. Leave missing or mismatched evidence unverified. Never dispatch or rerun.

The linked independent offline race checks passed at the historical heads below. No test result is claimed for this source snapshot.

- [#1983 verification](https://github.com/3rkes/ci-verification-layer/pull/1983#issuecomment-7826214190) at `a71e87d0edda1fc858b6c37a9a7c8314319b1e12` covered [typed nil reader rejection](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/evidenceframe/frame_test.go) in [ReadObject](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/evidenceframe/frame.go).
- [#1986 verification](https://github.com/3rkes/ci-verification-layer/pull/1986#issuecomment-7826213366) at `73f832befee4450618a494c2a83f7ce2bbd823d0` covered incomplete identities in [TestIncompleteIdentityWithholdsWindowCounts](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/selfservequality/report_test.go).

## Acceptance boundary

[#283](https://github.com/3rkes/ci-verification-layer/issues/283) covers synthetic provenance only. [D14a](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/docs/decisions.md#d14a--one-own-repository-p1-waste-report-path-check) limits the short-window path check to this repository. It neither consumes nor satisfies [D14](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/docs/decisions.md#d14--one-public-waste-report-acceptance-run). The [synthetic benchmark](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/services/wastereport/selfservebenchmark/main.go#L125-L147) stops its clock immediately after JSON serialization, before writing to stdout. It excludes durability checks and independent reopening of the outputs, so it cannot establish D14 timing. This handoff authorizes no runs, reuse of held work or alternate routes.

Holds and gates: #44, #391, #392, #408, #1477, #1478, #1819, #1976, #1978, #1979.

## Next steps

1. Await the decision on #1819. Require a recorded disposition and agreed evidence contract before any dependent implementation.
2. Keep #1477 and #1478 gated. For #392 and #391 readiness, require pinned native JSON and text plus an independent comparison of repository, UTC bounds, exact roster and retry subtotal. A manifest cannot supply missing fields.
3. Only after #391 and #392 are ready, confirm unused D14 authorization and clearance of applicable holds. The [acceptance contract](https://github.com/3rkes/ci-verification-layer/blob/2f238979cdbde1c8d33ec63f52e60026c75e9fe7/docs/waste-report-verification.md) requires one anonymous read-only public REST exercise with a large public OSS target and this control over identical preselected 30-day UTC bounds. Keep normalized captures local. Independently recount both run, attempt and job rosters, mark mismatches unknown and verify all four original outputs through durable reopen. Require one uninterrupted interval from first request through final verification strictly below 900 seconds.
