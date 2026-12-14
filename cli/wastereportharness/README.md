# Offline waste-report handoff fixture

From the repository root, on Linux using the installed Go toolchain:

```sh
cd cli/wastereportharness
GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off go vet ./...
GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off go test -race -count=1 -v ./...
```

The fixture makes one in-memory reader request for the half-open UTC window November 1 through December 1, 2026. The command's JSON includes only a synthetic marker, the window, status, and minutes. Verified synthetic zero is a number; incomplete or missing history returns an unverified status and null minutes. The process checks cancellation with an interrupt after the fake reader starts. Cancellation returns no report and a fixed message; invalid arguments are not echoed.

Process timings are synthetic and Linux verification does not establish cross-platform signal behavior, real-provider performance, accounting, or production readiness. No access, workflow, data contract, or runtime dependency is added.
