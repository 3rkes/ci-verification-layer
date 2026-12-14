# Offline unassigned job summary

Run from the repository root with Go 1.23 and its standard library.

```sh
cd services/wastereport/unassignedsummary
GOTOOLCHAIN=local GOPROXY=off go run . < testdata/pinned.json
```

The synthetic example has 63 observed job-seconds, all unassigned. The second attempt accounts for 2 of those seconds. Two further executions retain their roster positions. In workflow `w` and run `old`, the fixture preserves first/build, second/build, first/missing (absent end), and first/reversed (invalid interval), in order. The identical first/build redelivery has already been collapsed. For this fixture only, 1 encodes first and 2 encodes second. The capture supplies no verified tested revision, so all four rows omit it. [Pinned synthetic capture](https://github.com/3rkes/ci-verification-layer/blob/10df65b5715004cb46979df7228ded03b88a09a9/api/waste-history/capture.json)

The measured_subset object sums only jobs with measured durations. It is null when no job has a measured duration, including when an allocation names an untimed job. An explicit zero duration produces a measured subset with zero observed seconds. The output contains aggregate counts only. It makes no inference about coverage, unrelated tests, flakes, savings or billed time.

The local JSON format accepts a jobs array and an optional allocations array. A local observation requires repository, run, positive attempt number and job. Attribution also requires matching, nonempty tested_revision values on the observation and claim. The separate allocation-controls fixture supplies synthetic revisions for these tests. Names and other metadata do not participate in the match. A single matching allocation with a positive whole-second amount up to the measured job duration moves only that amount. Multiple claims for the same identity are ambiguous. Missing or null job seconds count as untimed even with a matching allocation. Explicit zero is a measured duration. Duplicate or incomplete job identities and invalid job durations reject the report.

## Verification

The [platform job on the base revision](https://github.com/3rkes/ci-verification-layer/blob/7ddaa9b346cb6f77565ad3974f5098e898098d4d/.github/workflows/ci-platform.yml) calls the [manifest discovery script](https://github.com/3rkes/ci-verification-layer/blob/7ddaa9b346cb6f77565ad3974f5098e898098d4d/.github/scripts/run-area-tests.sh). From the repository root run its Go checks for this module offline:

```sh
GOTOOLCHAIN=local GOPROXY=off .github/scripts/run-area-tests.sh services/wastereport/unassignedsummary
```

[TestPinnedHistory](main_test.go) covers PinnedWithoutAllocations and BothRevisionsAbsent.

[TestUnassignedSummary](main_test.go) exercises DifferentExactRetrySameAliases, ForeignTestedRevision, ExactSecondAttempt, PartialMeasuredAmount, DuplicateClaims, AliasOnly, ExcessAllocation and AllocatedUntimedJob. Each case checks the entire aggregate output.

[TestAllDurationsUnknown](main_test.go) compares UnknownDespiteAllocation and VerifiedMeasuredZero.
