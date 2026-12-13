# Synthetic flaky and unrelated test work

From the repository root, run the offline fixture with Go and a race-enabled toolchain.

```sh
(cd services/selection && GOPROXY=off go test -race -count=1 -v -run '^TestSyntheticWasteCategoryUnion$' ./wastecategoryunion)
```

| Synthetic occurrence | Observed test-work seconds | Flaky | Unrelated |
| --- | ---: | --- | --- |
| A, attempt 1 | 4 | yes | no |
| A, attempt 2 | 6 | no | yes |
| B, attempt 1 | 8 | yes | yes |
| C, attempt 1 | 10 | no | no |

The expected synthetic subtotals are 12s flaky, 14s unrelated, 8s intersection and 18s union. Adding both categories gives 26s and counts B twice. Each retry has its own classification. These seconds measure observed test work only.

Separate controls cover absent evidence in either dimension. One positive verifies union membership even when intersection membership is unknown. A measured zero contributes a known 0s. A subtotal without any qualifying measurement stays unmeasured.
