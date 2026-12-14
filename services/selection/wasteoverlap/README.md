# Observed test time for one job attempt

Supply one row per distinct test execution with half-open endpoints in milliseconds on the same clock. Supply job wall duration independently. These fixtures model explicit endpoints. The committed test-events.v1 contract has duration_ms and observed_at, but does not establish a start/end interval. Do not synthesize one from the event observation time.

Known active seconds sum the lengths of fully timed rows. Known occupied seconds measure their interval union, excluding gaps and counting concurrent execution once. Occupied seconds are bounded above by active seconds. Both are lower bounds over the supplied rows when any endpoint is missing. Assigned and unassigned counts describe those rows only. With no complete interval both subtotals are unknown. A measured zero-length interval contributes an observed zero. Job duration remains unknown unless separately supplied.

| Synthetic input (seconds) | Known active | Known occupied | Job wall | Unassigned |
| --- | ---: | ---: | ---: | ---: |
| [0,8), [9,16) | 15 | 15 | 20 | 0 |
| [0,8), [5,12) | 15 | 12 | 20 | 0 |
| [0,8), [5,?) | 8 | 8 | 20 | 1 |

From the repository root run `.github/scripts/run-area-tests.sh services/selection services/model`. From services/selection run `go test -count=1 -v ./wasteoverlap -run '^TestSyntheticTiming$'` for the named offline suite. These checks cover fixture arithmetic and the local selection workflow. They provide no evidence about customer history, live selection, billing, or realized savings.
