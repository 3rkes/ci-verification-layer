# Clock source identity

This test-local fixture binds fictional millisecond receipts to independently labeled observations by clock source and timing grain. Each row describes one fictional job with one test case.

| Input | Expected elapsed-test (test-reporter, test-case) | Expected runner-time (runner-clock, job) |
| --- | --- | --- |
| Both clocks measure 17 ms | 17 ms | 17 ms |
| Replace the elapsed receipt with another copy of the runner receipt | absent | 17 ms |
| Only the elapsed receipt | 17 ms | absent |
| Each source reports 17 ms at the other grain | absent | absent |
| Runner reports 29 ms, test reporter reports 0 ms | 0 ms | 29 ms |

From the repository root, run:

```sh
cd services/selection
go test -count=1 -v -run '^TestClockSourceIdentity$' ./wasteclockidentity
go vet ./...
go test -race ./...
```

The focused command runs all five table rows. The Selection workflow discovers the package through the module's recursive Go test command.
