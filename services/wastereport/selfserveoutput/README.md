# Local GitHub Actions waste report

From the repository root with Go 1.23 or later (standard library only):

```sh
cd services/wastereport/selfserveoutput
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off
go run .
go run . --case partial_rates --format json --include-model
go test -count=1 ./...
```

The command reads the repository fixtures relative to this module directory.

Choose complete, partial_rates, known_empty, missing_history or created_window_gap.
Both formats describe the UTC half-open November 2026 window. The first four
cases use reported job minutes in the committed dashboard/testdata/waste-report
fixture. The optional model sums priced minutes times the synthetic per-change
rate in USD cents. The partial_rates case has complete timings and rates for
only 20 of 50 minutes. Its 60-cent subtotal covers those 20 minutes.
The created_window_gap case uses api/history/created-window-gap.json, where a
run-created listing misses an older parent's retry. Coverage is partial and
the full-window minutes are unknown. A verified empty window has measured zero.

Tests run the local command against both formats, check repeatable bytes, known
values, and unknown evidence. They establish fixture rendering only. The inputs
provide no billing records, causal waste attribution, realized savings or
selector savings. Live collection, historical coverage and the 15-minute
delivery target remain unverified. Issue #44 still gates shadow use and
selection savings.
