# Simulated P1 job accounting

Each row is one distinct synthetic job attempt. The two flags describe the whole
attempt in this fixture. Their intersection has its own additive bucket.

| Attempt | Classification | Observed seconds |
| --- | --- | ---: |
| build | Ordinary | 37 |
| docs-test | Unrelated only | 19 |
| clock-retry | Flaky retry only | 11 |
| docs-clock-retry | Both | 7 |
| empty-job | Ordinary | 0 |
| untimed-test | Unrelated | Unknown |

The observed subtotal is 37 + 19 + 11 + 7 + 0 = 74 seconds across 5 of 6 jobs.
Unrelated work including overlap totals 26 seconds. Flaky retries including
overlap total 18 seconds. Adding those inclusive figures would count 7 seconds
twice. The untimed attempt stays in coverage and its duration remains unknown.

Swapping the single-label assignments preserves 74 seconds and 5/6 coverage,
but moves the unrelated-only bucket from 19 to 11 and retry-only from 11 to 19.
The negative test checks that this allocation fails the same ledger comparison.

Run offline in this directory with Go 1.23:

    GOWORK=off GOTOOLCHAIN=local GOPROXY=off go test -v -count=1 ./...
