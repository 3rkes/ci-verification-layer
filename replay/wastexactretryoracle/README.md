# Exact retry ledger

All input is synthetic. Each case lists every delivery for a single run. Attempt 1 is the original. Identical deliveries of the same attempt count once. Times are integer seconds on a synthetic clock.

| Case | Original observed | Retry observed | Overall observed | Verified retry |
| --- | --- | --- | --- | --- |
| partial | 119 − 100 = 19 | 137 − 130 = 7 | 19 + 7 = 26 | Unknown. Attempt 3 has no end time. |
| zero | 119 − 100 = 19 | 130 − 130 = 0 | 19 + 0 = 19 | 0 seconds. The only retry has both endpoints. |
| unknown | 119 − 100 = 19 | 0 seconds observed | 19 + 0 = 19 | Unknown. The only retry has no end time. |

From the repository root, run the hosted replay discovery command locally with the replay area selected.

```sh
.github/scripts/run-area-tests.sh replay
```
