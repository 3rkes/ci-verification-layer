# Offline per-test model

For one repository, train on ordered, non-overlapping, completed full-suite runs
with the same test inventory. Score a later change using that inventory. Both
entry points return FullSuite on unusable input. Successful scoring returns a
Score per exact runner ID. Its failure_score is available for an audit reason.
These local types carry no selection policy or calibrated confidence guarantee.
Callers must enforce their own deadline around any native work.

The file-history feature counts earlier full runs touching at least one changed
file, giving each matching run one vote. Missing history uses -1 for rates and
elapsed seconds. Training extracts each row before adding that run's labels.
Prediction uses the frozen training history, including for recency features.
Retrain to advance that snapshot.

LightGBM 4.6.0 (MIT) provides the requested CPU gradient-boosted trees through
its native wheels. The service manifest pins it and its numerical dependencies
locally for Python 3.12. Training fixes the seed, CPU thread count and column
histogram mode. Repeatability is tested within the same build and platform.

## Simulated replay

Run the repository workflow from the root with
`.github/scripts/run-area-tests.sh services/selection services/model`.
The test module includes 12 invented full runs for training and two later
changes for evaluation. Both later changes use the same frozen model.
The comparison runs the full suite before and hypothetically runs just the
highest-ranked test after, breaking ties by exact test ID. The one-test budget
exists only in this fixture.

| Held-out change | All failures | Full suite seconds | Ranked seconds | Seconds saved | Full suite misses | Ranked misses |
|---|---:|---:|---:|---:|---:|---:|
| 13 | 1 | 30 | 12 | 18 | 0 | 0 |
| 14 | 2 | 30 | 16 | 14 | 0 | 1 |
| Total | 3 | 60 | 28 | 32 | 0 | 1 |

Change 14 would miss tests/test_math.py::test_add at score 0.06551359982133317.
Durations are simulated serial test-seconds. The difference is 32/60 minutes
of test work. Parallelism, setup time, wall-clock savings and billed minutes
are unmeasured. Recorded-history acceptance requires approved chronological
PR change metadata and exhaustive timed full-suite outcomes with stable IDs.
The selection.v1 contract from #1 merged in PR #37. The synthetic audit
fixture calls `train` and `Model.score`, preserving each opaque ID as
`test_id` and using its finite failure score as
`{"rule": "model_score", "score": ...}`. A full-suite fallback supplies no
score rows. Issue #7 coverage integration remains open. Recorded-history
review also remains pending owner approval of the exact source and handling
(#44), followed by evaluation of savings and misses on that evidence.
