# Synthetic job-state reconciliation

Each fake job ID identifies one attempt. Offsets use a single synthetic clock.
The skipped job has no interval. The zero-duration job starts and ends at second 1.
Cancellation yields 12 − 2 = 10 seconds and timeout yields 23 − 3 = 20 seconds.
The fifth job starts at second 4 and reports completion without an end.

| Evidence for fifth job | Explicitly not run / jobs | Started / jobs | Measured / started | Zero / measured | Unknown / started | Conflicting / jobs | Measured subtotal |
|---|---|---|---|---|---|---|---|
| Missing end | 1/5 | 4/5 | 3/4 | 1/3 | 1/4 | 0/5 | 0 + 10 + 20 = 30 s |
| Later completion ends at 11 | 1/5 | 4/5 | 4/4 | 1/4 | 0/4 | 0/5 | 30 + (11 − 4) = 37 s |
| Also reports cancellation ending at 13 | 1/5 | 4/5 | 3/4 | 1/3 | 1/4 | 1/5 | 0 + 10 + 20 = 30 s |

The contradictory terminals agree on the start and disagree on the end.
The fifth duration is unknown. The other three measured intervals retain their
values. Repeated deliveries count once per identity.

From the repository root, run the platform checks offline:

```sh
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off bash .github/scripts/run-area-tests.sh services/wastereport/jobstatefixture
```
