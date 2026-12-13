# Offline waste coverage fixture

From the repository root run:

```sh
(cd services/selection && go test -count=1 -v ./wastecoverage -run '^TestWasteCoverageEvidence$')
.github/scripts/run-area-tests.sh services/selection services/model
```

The fixture declares the full synthetic change separately from versioned per-test measurements. It uses the committed selection change type and test-events normalizer. Covered means the measured paths intersect the declared change. Unrelated means a complete measurement was disjoint, including an explicitly measured empty set. Missing evidence, stale identity and a partial change leave attribution unknown. The fixture computes no minutes or estimates. These observations say nothing about whether a test could fail, production joins, live selection, savings or miss rates.
