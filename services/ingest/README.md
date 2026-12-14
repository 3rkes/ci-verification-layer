# Offline plugin event ingest

Call `ingest.Handle(ctx, writer, reader)` with one UTF-8 JSON object. It checks
the closed shape, identifiers, enums, UTC timestamp, integers and coverage paths
from `api/test-events.v1.schema.json` before calling the injected writer. The
local profile accepts at most 65,536 bytes per delivery (reads at most one extra
byte to detect overflow), nonnegative signed 64-bit integers and UTC timestamps
parseable by Go's RFC3339 parser. Duplicate keys and unpaired UTF-16 escapes
are rejected. Coverage order is preserved. An absent array means unmeasured.

A writer must atomically compare and retain using the tuple (repo, head SHA,
runner, run ID, run attempt ID, test ID, test attempt). The test fake returns
accepted on first insertion, duplicate on identical decoded evidence, and
conflict on any changed evidence at that identity. A conflict preserves the
original. The scope is one fake instance in one process for its lifetime.
Writer errors propagate to the caller. This package has no listener. Durable
queueing and storage depend on #25, and forwarding requires separate approval.

From the repository root, run the existing format-aware schema fixture, then
exercise the handler with the same deliveries. Requires Go 1.23 and the existing
API fixture's Python jsonschema environment.

```sh
python3 -B services/ingest/testdata/launch-events/check.py -v
cd services/ingest
go test -race -count=10 ./...
go vet ./...
go test -run '^$' -bench '^BenchmarkLaunchSequence$' -benchtime=10000x -count=3 -cpu=1 -benchmem
```

Each benchmark operation processes the five synthetic JSON objects from
`testdata/launch-events/deliveries.json` serially (373, 373, 394, 393 and
418 bytes). Each operation starts a fresh memory queue, calls Handle five
times, checks three accepted, one duplicate, one conflict and three retained
identities, then discards the queue. Fixture disk reads are outside the timer.
Each sample is 50,000 deliveries on one logical CPU. The separate race test
releases 64 goroutines together, half delivering each of two competing
observations, and checks one accept, 31 duplicates and 32 conflicts.

Sample on Linux amd64, Xeon Platinum 8573C, Go 1.23.12:

| Sample | ns/five deliveries | Bytes/five deliveries | Allocations/five deliveries |
| --- | ---: | ---: | ---: |
| 1 | 99,602 | 37,873 | 1,022 |
| 2 | 109,126 | 37,871 | 1,022 |
| 3 | 104,678 | 37,876 | 1,022 |

The measurements include validation, fake writes and assertions. Network,
backpressure, crash recovery, multi-process coordination and durable storage
are outside the measured workload.
