# Waste report display fixture

Each case covers November 1–30, 2026 UTC for a fictitious team-owned repository.
The rows represent distinct changes and their reported GitHub Actions job minutes.
All numbers, USD runner rates and test names are synthetic. Run the acceptance
check from the repository root with Python 3.9+ (standard library only):

```sh
python3 dashboard/testdata/waste-report/check.py
```

In `cases.json`, `expected` gives the display for each metric. CI minutes
already include the unrelated tests and flaky retries. Each retry entry gives
the extra minutes spent rerunning that test. For these cases, estimated savings
price only the unrelated-test minutes at each change's assumed cents per minute.
Agent share counts distinct changes regardless of duration.

| Case | Hand check |
| --- | --- |
| Complete | 40 + 10 = 50 CI minutes. Cost is 40 × 2 + 10 × 4 = 120¢. The 12 + 2 unrelated minutes yield estimated savings of 12 × 2 + 2 × 4 = 32¢. One of two changes was agent-written. Rerunning test_clock took 3 minutes. |
| Partial rates | Both changes have timings. Only 20 of 50 CI minutes and 5 of 15 unrelated minutes have a rate. At 3¢/min their subtotals are 60¢ and 15¢. Display the priced fraction with each partial estimate. Both changes were human-written and neither recorded a flaky retry. |
| Missing history | A null change list means the history is unavailable. Every metric displays Unknown, including the flaky-test list (encoded as null). |
| Known empty | An observed empty window has zero additive minutes and dollars and an empty flaky-test list. The agent-share denominator is zero, so display N/A (no changes). |
