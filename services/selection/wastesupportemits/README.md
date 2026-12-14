# Supported observations in a mixed roster

This test-local fixture counts fictional execution seconds. Fern uses Go’s test runner and has complete coverage of one file. Mica uses a fictional unsupported runner. Its apparent coverage is deliberately disjoint from the change, so accepting it would inflate the unrelated subset.

| Case | Observed rows / seconds | Supported rows / seconds | Unrelated seconds within supported subset | Unavailable |
| --- | --- | --- | --- | --- |
| Mixed, leaf.go changed | 2 / 30 | 1 / 12 | 12 | mica, 18 seconds, `unsupported_producer` |
| Positive control, fern.go changed | 1 / 12 | 1 / 12 | 0 | none |

The mixed result retains both rows. Mica has an empty classification and an explicit reason. The control demonstrates a measured zero when the known runner covers the changed file.

From `services/selection` run `go test -count=1 -v ./wastesupportemits`. The Selection workflow discovers the package through the module’s `go vet ./...` and `go test -race ./...` commands.
