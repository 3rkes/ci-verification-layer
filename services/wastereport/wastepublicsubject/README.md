# Offline public subject preflight

This test-only module renders synthetic fixtures in memory. Text and JSON expose the approved fictional slug only when the fixture's immutable ID exactly matches the independently supplied expected ID. Every rejected fixture renders the label `unavailable`.

All inputs are literals in the test file. The preflight has no production entry point, uses no credentials or provider APIs, and neither reads customer data nor publishes fixtures. Report assembly and production rendering are outside its scope.

From the repository root, run the Platform discovery script with Go 1.23 and a C compiler installed:

```sh
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOFLAGS='-count=1 -v' .github/scripts/run-area-tests.sh services/wastereport/wastepublicsubject
```
