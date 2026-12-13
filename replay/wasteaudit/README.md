# Offline waste audit for issue 285

From the repository root, run `node replay/wasteaudit/audit.js` to print the
synthetic report. Run `npm --prefix replay test` for the replay area's normal
discovery suite. Both commands use Node built-ins and checked-in data.

Recorded public evidence is unavailable for this audit. The independent oracle
reads the synthetic GitHub Actions examples in `api/history/transcript.json`
and (in tests) `api/history/created-window-gap.json`. It uses no live adapter.
The proposed #283 seam is design context only.

## Hand calculation

The 30-day UTC window includes job starts on or after November 1, 2026 at
00:00 and before December 1 at 00:00. The parent run predates the window.
Four distinct jobs across two run attempts qualify. The repeated first build
counts once at 61 seconds. In this fixture only, attempt `second` of run
`old` in repository `r` is the retry. Its build starts one second before
the end and lasts two seconds. Job membership uses start time, so both seconds
count. The measured subtotal is 63 job-seconds (1.05 job-minutes), including
two retry seconds. The missing and reversed endings leave two durations and
the all-job total unknown. Retry time alone gives no evidence of flakiness.

Negative controls exclude starts before the window and at its upper bound.
An empty created-window listing can omit an older run's retry. Partial or
interrupted enumeration leaves totals unknown, including when no rows were
returned. A complete empty enumeration yields zero. These results check
fixture accounting only. Customer history, test attribution, modeled costs,
actual billing and realized or selector savings remain unassessed. Issue #44
still gates shadow use and selection savings.
