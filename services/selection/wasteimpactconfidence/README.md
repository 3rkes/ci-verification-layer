# Impact evidence version

This offline Go test freezes one fictional observation independently of the impact inference. Run `run-A` recorded 37 seconds for `test-A`. Both inferences name that run and test and claim unrelated work. Only the control supplies the recognized evidence version.

| Case | Evidence version | Observed seconds | Unknown seconds | Unrelated seconds |
| --- | --- | ---: | ---: | ---: |
| missing_marker | absent | 37 | 37 | 0 |
| bound_control | impact/v1 | 37 | 0 | 37 |

The rows are separate evaluations of the same observation. The assertion checks its identity and duration as well as both attribution totals. All inputs and attribution code live in the test file.

From the repository root, run the named cases and the Selection Go module checks:

```sh
cd services/selection
go test -count=1 -v -run '^TestImpactEvidenceVersion$' ./wasteimpactconfidence
go vet ./...
go test -race -count=1 ./...
```
