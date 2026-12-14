# Offline unassigned job summary

Run from the repository root with Go 1.23 and its standard library.

```sh
cd services/wastereport/unassignedsummary
GOTOOLCHAIN=local GOPROXY=off go run . < testdata/pinned.json
```

The synthetic example has 63 observed job-seconds, all unassigned. The second attempt accounts for 2 of those seconds. One additional job has no timing. The measured_subset object sums only jobs with measured durations. It is null when no job has a measured duration, including when an allocation names an untimed job. An explicit zero duration produces a measured subset with zero observed seconds. The output contains aggregate counts only. It makes no inference about coverage, unrelated tests, flakes, savings or billed time.

The local JSON format accepts a jobs array and an optional allocations array. Each row uses repository, tested_revision, run, positive attempt number and job as its exact identity. Names and other metadata do not participate in the match. A single matching allocation with a positive whole-second amount up to the measured job duration moves only that amount. Multiple claims for the same identity are ambiguous. Missing or null job seconds count as untimed even with a matching allocation. Explicit zero is a measured duration. Duplicate or incomplete job identities and invalid job durations reject the report.

## Verification

The [platform job on the base revision](https://github.com/3rkes/ci-verification-layer/blob/967065433d320730ae1d9904b14d894bfbefae89/.github/workflows/ci-platform.yml) calls the [manifest discovery script](https://github.com/3rkes/ci-verification-layer/blob/967065433d320730ae1d9904b14d894bfbefae89/.github/scripts/run-area-tests.sh). From the repository root run its Go checks for this module offline:

```sh
GOTOOLCHAIN=local GOPROXY=off .github/scripts/run-area-tests.sh services/wastereport/unassignedsummary
```

[TestUnassignedSummary](main_test.go) exercises PinnedWithoutAllocations, DifferentExactRetrySameAliases, ForeignTestedRevision, ExactSecondAttempt, PartialMeasuredAmount, DuplicateClaims, AliasOnly, ExcessAllocation and AllocatedUntimedJob. Each case checks the entire aggregate output.

[TestAllDurationsUnknown](main_test.go) compares UnknownDespiteAllocation and VerifiedMeasuredZero.
