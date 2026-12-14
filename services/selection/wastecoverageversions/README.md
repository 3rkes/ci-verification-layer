# Coverage revision binding

This offline Go fixture reviews fictional coverage for a change to `kite.go`. The observed roster supplies all durations. Run 41, attempt 1, unit job recorded Flight occurrences 1 and 2 at 7 and 11 seconds. The other observations differ from the first in one field each: attempt 2 (13 seconds), integration job (17), run 42 (19), and Landing test (23).

Each export stamps its own revision. Atlas-1 maps the first occurrence elsewhere and the next two to the changed file. Atlas-2 maps the first to the changed file and the second elsewhere. Only an exact occurrence in the reviewed revision supplies a classification.

| Reviewed | Available | Measured | Touches change | Elsewhere | Unknown |
|---|---|---:|---:|---:|---:|
| atlas-1 | old | 6 / 90 | 2 / 24 | 1 / 7 | 3 / 59 |
| atlas-2 | old | 6 / 90 | 0 / 0 | 0 / 0 | 6 / 90 |
| atlas-2 | current and old | 6 / 90 | 1 / 7 | 1 / 11 | 4 / 72 |

Cells show occurrence count / seconds. In the mixed case the four unknown observations retain 13 + 17 + 19 + 23 = 72 seconds.

From the repository root:

```sh
cd services/selection
go test -count=1 -v -run '^TestCoverageRevisionBinding$' ./wastecoverageversions
go vet ./...
go test -race ./...
```
