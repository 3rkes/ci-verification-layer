# Joined attribution ledger

This offline test models a single fictional run. Coverage joins on test, matrix cell and attempt. An explicit retry link must resolve to an earlier observed attempt of the same test in the same cell.

| Test and cell | Attempt | Observed seconds | Verified retry seconds | Coverage |
|---|---:|---:|---:|---|
| A, linux | 1 | 11 | 0 | alpha.go |
| A, linux | 2 | 5 | 5 | alpha.go |
| B, linux | 1 | 7 | 0 | Unassigned |

The three executions contribute 23 observed seconds. B's coverage record belongs to the mac cell. Cached C reports 7 seconds from a prior execution. Substituting C for B would preserve the total, so the test compares the full roster and every assignment with a hand-pinned expectation. The same expectation applies to reverse delivery and exact redelivery of A's retry.

From `services/selection`, run:

```sh
go test -count=1 -v -run '^TestJoinedAttributionLedger$' ./wasteattributionjoined
go vet ./...
go test -count=1 -race ./...
```

All durations describe fictional executions in this fixture.
