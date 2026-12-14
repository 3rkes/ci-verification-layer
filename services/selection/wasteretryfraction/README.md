# Original failure effort

This offline Go test reconciles two synthetic timed attempts with a separately supplied original-attempt identity. The observation roster pins the failed original (run-a, 17 seconds) and its distinct successful retry (run-b, 43 seconds). The metric sums failed seconds whose attempt ID matches the synthetic original identity receipt.

| Receipt | Failed seconds observed | Successful retry seconds observed | Total seconds observed | Verified original failure seconds |
| --- | ---: | ---: | ---: | ---: |
| run-a | 17 | 43 | 60 | 17 |
| unmatched-id | 17 | 43 | 60 | 0 |

From the repository root, run the two cases and the owning Go suite:

```sh
cd services/selection
go test -count=1 -v ./wasteretryfraction
go vet ./...
go test -race ./...
```
