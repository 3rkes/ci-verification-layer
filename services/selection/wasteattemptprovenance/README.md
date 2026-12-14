# Tested revision across reruns

From services/selection, reproduce the two independent controls with:

```sh
go test -count=1 -v -run '^(TestDistinctAttemptTiming|TestTestedRevisionAcrossReruns)$' ./wasteattemptprovenance
```

In this offline synthetic fixture, workflow A observes 11 and 17 seconds on attempts 1 and 2 at the same tested revision (40 a characters). The branch has advanced to the superseding revision (40 b characters) by attempt 2. Workflow B explicitly tests that superseding revision for 23 seconds. Workflow C observes 29 seconds but lacks a tested revision. Its branch head alone would incorrectly identify it as human.

The four observed attempts total 80 synthetic seconds. The provenance denominator is three change units: A is agent, B is human and C is unknown. A alone contributes one unit both before and after its retry.
