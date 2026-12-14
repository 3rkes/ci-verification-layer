# Matrix-cell coverage isolation

From `services/selection`, run the named synthetic fixture locally.

```sh
go test -count=1 -v ./wastecrossrunnercoverage -run '^TestMatrixCellCoverageIsolation$'
```

Both executions report TestParse in parser_test.go and 12 observed seconds. Only Linux job-101 has complete coverage of parser.go, disjoint from the changed formatter.go. macOS job-102 retains all 12 seconds as unknown with missing or foreign evidence. The controls also vary execution ID and runner independently. Each case reconciles 24 observed seconds into 12 proven unrelated and 12 unknown. These are synthetic fixture measurements.
