# Advisory check ownership fixtures

From this directory with Go 1.23 or later and a race-enabled Go toolchain, run:

```sh
GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -race -count=1 -v ./...
```

The tests call ReportCheckSummary with the repository's shared adapter types. A same-name foreign check shares all decision metadata with the proposed advisory. Two simultaneous publishers and a later retry must leave the foreign record intact and create exactly one neutral owned record. Missing authenticated or stored ownership must produce an error before any write. A stale partial observation preserves established evidence, and conflicting head reuse fails before mutation.

All records are synthetic. The in-memory lock models atomic publication. These tests establish fixture behavior only. Live provider identity, cross-process atomicity, transport reconciliation, permissions and customer CI behavior require independent evidence.
