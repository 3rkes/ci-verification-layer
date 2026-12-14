# Synthetic 30-day waste-report benchmark

From the repository root, run with Go 1.23 (standard library only):

```sh
cd services/wastereport/selfservebenchmark
export GOPROXY=off GOTOOLCHAIN=local
go vet ./...
go test -race -count=1 -v ./...
go run .
```

The fixture models November 2026 UTC, using the pinned job-start window and
normalized synthetic records in `api/history/transcript.json`. Each day contains
16 independent copies of its workload. Within each copy a 61-second job is
redelivered, an independent retry starts at 23:59:59 and lasts two seconds,
one job has no end, and another has reversed timestamps. Every copy keeps its
job-start day and entire elapsed duration, including the retry ending in December.
This fixed mix exercises pagination and missing evidence. Its frequency and
volume are fixture choices, with no empirical claim about customer workloads.

Acquisition reads at most 30 in-memory pages of 80 records and uses a
5-second monotonic deadline checked before and after each bounded page read.
A late page is discarded. Timeout, call exhaustion and a truncated listing
retain previously accepted observations and mark coverage incomplete.
The clock covers acquisition, identity deduplication and duration accounting,
and JSON report serialization. End-to-end elapsed runs from the first read
setup through serialized report availability. Fixture construction, process
startup, timing metadata and stdout are outside the measurement.

A complete traversal yields 2,400 deliveries, 1,920 distinct jobs, 960
unmeasured jobs and 30,240 measured seconds (30 × 16 × 63).
Full-window seconds remain unknown. Tests check these quantities, elapsed
arithmetic, page limits, deterministic timeout, partial retention, empty and
unknown results. Only exact duplicates occur in this fixture. A conflicting
redelivery is a fixture error.

The benchmark measures local processing of already normalized pages. It omits
provider discovery, network delays, throttling, persistence, production
accounting and UI integration. The report represents synthetic observations.
Costs, unrelated-test minutes, agent share, flake attribution, modeled or
realized savings and actual billing are unavailable here. The live under-15-minute
acceptance remains unverified. Issue #44 still gates shadow mode and selector
savings.
