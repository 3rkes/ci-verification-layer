# Launch event acceptance fixture

From the repository root, run the five synthetic deliveries through the existing
consumer example and its format-aware `test-events.v1` schema validator. Use
Python 3 and the repository's existing API test dependency, jsonschema 4.18+.

```sh
python3 -B services/ingest/testdata/launch-events/check.py -v
```

The team-owned example decision skipped this test. Rows are in delivery order.
Counts below describe retained evidence for that decision.

| Delivery | Expected outcome | Attempts | Observed misses |
| --- | --- | ---: | ---: |
| Original failure, coverage absent | Coverage unmeasured | 1 | 1 |
| Identical redelivery | Count once | 1 | 1 |
| Same identity with a pass, 999 ms and empty coverage | Surface a conflict and retain the original failure, 25 ms and unmeasured coverage | 1 | 1 |
| Passing in-run retry, test attempt 2 | Retain both attempts. Empty coverage measures zero paths | 2 | 1 |
| Retried CI run, test attempt 1 | New run attempt records a second failure and one covered path | 3 | 2 |

Retained durations total 75 ms. Two attempts measured coverage and one of those
measured zero paths. The conflict leaves the comparison incomplete, so a final
miss total is unavailable even though two failure occurrences remain on record.
This local fixture checks accounting semantics only. Live ingest, persistence,
concurrent delivery and throughput remain unverified.
