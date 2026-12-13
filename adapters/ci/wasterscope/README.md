# Synthetic repository scope

The public entry point is `Summarize`. Each page identifies the repository for all of its immutable run/job pairs. Zero is a missing ID. An alias is an opaque synthetic label. A conflicting or missing identity makes coverage partial for the whole traversal. The report preserves distinct, valid observations in first-seen order.

A known total requires a bound ID, at least one matching page, explicit exhaustion and valid identities throughout. A matching, exhausted empty page measures zero jobs. A partial traversal leaves the total unknown.

From the repository root, using a local Go 1.23-compatible toolchain:

```sh
cd adapters/ci/wasterscope
GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -count=1 -v ./...
```

Package for hosted discovery: `ci-verification-layer/adapters/ci/wasterscope`. The fixtures exercise synthetic identity, traversal and counting only. Provider pagination, production history coverage, CI minutes and savings require independent evidence.

Local test result: PASS, nine synthetic subtests (Go 1.27.5, module language version 1.23). Hosted CI and the Go 1.23 compiler were not run.
