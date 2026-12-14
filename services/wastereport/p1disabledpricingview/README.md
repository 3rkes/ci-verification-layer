# Standalone P1 worksheet for disabled pricing

Use this manual worksheet to review two internal specimens of the same observed
jobs. Every timestamp and rate is invented. “Observed” means present in the
fixture. Neither specimen provides measured provider evidence or actual billing.

## Fixed input

Both jobs belong to synthetic run R, attempt 1. Times are whole seconds after
00:00:00 UTC on 2030-01-01. Each row is one distinct execution.

| Job | Start | End |
|---|---:|---:|
| A | 5 | 50 |
| B | 18 | 33 |

For the first specimen enable the local model and explicitly assign both jobs
a rate of 0 synthetic cents per job-minute. For the second specimen disable
pricing and use the identical job rows. No other input changes.

## Expected observations

These hand-worked expectations are independent of report output. A contributes
45 seconds and B contributes 15. Their overlap counts toward both jobs.
The observed job time is exactly one job-minute in each specimen.

| Internal specimen | Observed jobs | Timed jobs | Observed job-seconds | Priced jobs | Modeled observed cost (synthetic cents) | Actual billing |
|---|---:|---:|---:|---:|---|---|
| Explicit zero rate | 2 | 2/2 | 60 | 2/2 | 0 | unknown |
| Pricing disabled | 2 | 2/2 | 60 | 0/2 | unknown | unknown |

Reject a disabled view showing zero modeled cents, even if the duration is
correct. Reject an enabled view showing unknown modeled cost: the rate was
explicitly supplied for both positive durations. Reject either view if turning
pricing off removes a timed job, reduces the observed subtotal to the 45-second
elapsed span, or presents an estimate as an actual charge.

## Offline reproduction

From the repository root, run this calculation with Python 3. Compare the
printed columns in order with the table above. The calculation reads no files
and contacts no service.

```sh
python3 - <<'PY'
jobs = [(5, 50), (18, 33)]
seconds = [end - start for start, end in jobs]
for label, rates in [("Explicit zero rate", [0, 0]), ("Pricing disabled", [])]:
    count = len(jobs)
    cost = sum(s * r for s, r in zip(seconds, rates)) // 60 if rates else "unknown"
    print(label, count, f"{len(seconds)}/{count}", sum(seconds),
          f"{len(rates)}/{count}", cost, "unknown", sep=" | ")
PY
```

This is an arithmetic and interpretation check for the standalone report.
It exercises no production renderer, defines no wire fields, and supplies
no benchmark timing or D14 verdict.
