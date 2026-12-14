# Standalone waste CLI packaging fixture

From the repository root on Linux/amd64, use a local Go toolchain supporting Go 1.23.0 and a C compiler for the outer race-enabled test:

```sh
cd cli/wastepackage
env GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off go vet ./...
env GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off go test -v -race ./...
```

TestStandalonePackaging resolves the compiler's own GOROOT/bin/go and checks the exact test runtime version in each stage. The shell harness stages only the two hash-pinned build inputs in separate temporary source directories with empty caches, homes and separate build outputs. Both builds target Linux/amd64 v1 with CGO disabled, -trimpath and -buildvcs=false. The harness compares the binary bytes and exercises the first binary from an unrelated directory. Its --fixture command reports unknown waste minutes. Missing, unsupported and extra arguments must exit 2 with usage on stderr and empty stdout.

Only Linux/amd64 is exercised. Each toolchain run compares its own pair of builds. A Go 1.27.5 run and a hosted Go 1.23.x run are independent trials. Production reports, live GitHub access, workflow integration, installation, distribution, shadow mode, billing and savings remain unverified.
