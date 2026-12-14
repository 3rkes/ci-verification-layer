# Simulated job status and conclusion evidence

Run from this directory with Go 1.23:

```sh
GOPROXY=off GOTOOLCHAIN=local go test -race -count=1 -v ./...
```

Each test decodes one fictional normalized JSON job attempt and compares the emitted record to the original by field and value. An omitted conclusion stays absent. A completed attempt with both timestamps can still supply elapsed time even when its conclusion is unknown. Equal observed endpoints give a measured zero. A running job with no end has no measured duration.

The Platform workflow discovers this module under services/ingest and runs its tests with the race detector. The fixture uses only the Go standard library.
