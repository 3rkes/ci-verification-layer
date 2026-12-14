# Full-suite reference cohort

Run from the repository root:

```sh
.github/scripts/run-area-tests.sh replay
(cd replay/fullsuitecohort && go test -race -v ./...)
```

This offline fixture pins each cohort in input order by synthetic run/attempt ID. Each attempt expects one unit job and one integration job on synthetic-linux-2cpu. Durations are observed integer runner-seconds. Parallel jobs each contribute their own duration.

| Attempt | Independent hand calculation |
| --- | --- |
| a/1 | 30 + 50 = 80. The second delivery of the same 30-second job contributes nothing further. |
| a/2 | 40 + 60 = 100. This retry is a separate full attempt. |
| b/1 | 50 + 90 = 140 |
| c/1 | 70 + 110 = 180 |
| d/1 | Integration job missing. Attempt total unknown. |
| e/1 | Two unit deliveries disagree (20 and 21). Attempt total unknown. |
| f/1 | Integration job uses synthetic-4cpu. Attempt excluded from the pinned profile. |

Odd cohort in delivery order: b/1, a/1, a/2. Sorted totals are 80, 100, 140. The middle value is 100 seconds. The even case adds c/1 and the three excluded attempts. Sorted comparable totals are 80, 100, 140, 180. The middle pair gives (100 + 140) / 2 = 120 seconds. With d/1, e/1 and f/1 alone the comparable count is zero and the median is unknown.

The fixture supplies full-suite membership, job identities, durations and runner profiles directly. It exercises reference arithmetic only. Production cohort selection, billing periods, savings and selector readiness are outside its scope. Recorded replay under #44 remains required.
