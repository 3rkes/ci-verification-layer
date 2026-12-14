# Nightly evidence at the observation deadline

This read-only review covers five independent synthetic nights in the [timeline inputs and expected checkpoints](https://github.com/3rkes/ci-verification-layer/blob/4083847f2b736a773b86ff1b08ab7d226efa6ae6/services/safetynet/testdata/nightly-observations/timelines.json). The [acceptance matrix](https://github.com/3rkes/ci-verification-layer/blob/4083847f2b736a773b86ff1b08ab7d226efa6ae6/docs/launch-acceptance.md#safety-net) requires a complete matched full run, an alert when evidence is overdue, and retention of lateness and observed misses. The fixture configures a 60-minute observation deadline. The separate product target measures 24 hours from the introducing change through detection and attribution.

| Fixture | Published gate | Hand-checked result |
| --- | --- | --- |
| Missing | Alert when the expected completion is absent. | Pending at 59, missing at 60 and 120. First alert at 60. Both final counts unknown. |
| Incomplete | Keep partial evidence outstanding and retain observed failures. | At 25, one skipped failure is visible. The duplicate at 45 adds none. At 60 and 120 the alert minute is 60 and both final counts remain unknown. |
| Late | Reconcile the original night and preserve its breached deadline. | Missing and alerted at 60, still missing at 74. At 75 the complete-late snapshot gives zero hits and two misses. First alert stays at 60. |
| On-time | Accept a complete observation at the deadline. | Pending at 59. The arrival at 60 precedes the overdue check. One hit, zero misses, no alert. |
| Repeated | Deduplicate identical delivery. | Replaying the minute-30 snapshot at 80 leaves one hit and one miss. No alert. |

## Reproduce by inspection

Open the pinned timelines and [checkpoint field definitions](https://github.com/3rkes/ci-verification-layer/blob/4083847f2b736a773b86ff1b08ab7d226efa6ae6/services/safetynet/testdata/nightly-observations/README.md). For each snapshot, compare the returned IDs with the three-test inventory. Count failed selected IDs as hits and failed omitted IDs as misses. Process arrivals before checking the deadline. Compare the state, first alert, final counts and observed lower bounds to each checkpoint.

- **Positive, on-time.** At 60, selected `alpha` fails and omitted `beta` and `gamma` pass. All three IDs are present. The one failure is a hit, so the final miss count is zero.
- **Negative, incomplete.** At 25, `alpha` passes and omitted `beta` fails. There is no result for `gamma`. The lower bound is one miss. Redelivery at 45 supplies no new ID. At 120 the final miss count is still unknown and the first alert is still minute 60.

At the last checkpoint of each case, the five expected nights comprise two on-time completions, one late completion, one incomplete night and one missing night. These are simulated counts. The [binding and terminal tests](https://github.com/3rkes/ci-verification-layer/blob/4083847f2b736a773b86ff1b08ab7d226efa6ae6/services/safetynet/nightstate/test_nightstate.py) separately check matching identity, attempts and terminal evidence. The [observer tests](https://github.com/3rkes/ci-verification-layer/blob/4083847f2b736a773b86ff1b08ab7d226efa6ae6/services/safetynet/nightobserver/observer_test.go) exercise retry and scope handling.

## Missing acceptance proof

The fixture supplies snapshots and expected alert timestamps. End-to-end proof still requires an independently scheduled default-branch full suite bound to the actual tested SHA, run and attempt, reconciled against expected nights in a real window. For each actual omitted failure, review needs the original decision and skip reason, introducing change, detection and attribution timestamps, unresolved age, delivered team alert and retraining receipt. These timelines cannot establish 24-hour performance or a measured miss rate.

[#236](https://github.com/3rkes/ci-verification-layer/issues/236) additionally requires exact-head advisory comparison, unchanged ordinary suite coverage and exit behavior, eligible summary denominators, recorded-history qualification and separate owner activation approval. All remain outside this fixture review.
