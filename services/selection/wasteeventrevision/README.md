# Classification correction and observed test time

From the repository root, run the fictional offline acceptance test with Go 1.23.

```sh
cd services/selection
go test -count=1 -v -run '^TestClassificationCorrectionPreservesObservedTime$' ./wasteeventrevision
```

Both captures use the same two execution observations. Version 1 attributes alpha (17 seconds) and beta (9 seconds) to related work. Version 2 reclassifies alpha as unrelated. The original report retains its labels, and both reports contain exactly 26 observed test seconds. Records for an absent test and a different run contribute zero rows. Only observations carry durations. This fixture exercises a test-local reporting model.
