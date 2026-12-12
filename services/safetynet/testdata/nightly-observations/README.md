# Nightly observation acceptance fixture

From the repository root, run `python3 services/safetynet/testdata/nightly-observations/check.py`. The checker replays each timeline against its expected checkpoints and exits nonzero on a mismatch.

All five cases are team-owned synthetic examples. Each case represents one expected full run for one tested revision. Event rows contain the elapsed minute after the expected nightly start and the full result snapshot received at that minute. Repeated deliveries refer to that same run. Checkpoint rows contain the minute, evidence state, first outstanding-evidence alert minute, final hits, final misses, observed hit lower bound and observed miss lower bound, in that order.

The **60-minute timeout is fixture configuration**. Product §4 sets a 24-hour detection and attribution goal and leaves the observation timeout unspecified. At minute 60, process arrivals first, then record one alert if complete evidence is still outstanding. The alert timestamp stays in the timeline after late evidence resolves the gap.

| Timeline | Evidence and alert | Final hits / misses |
|---|---|---|
| On-time | Pending at 59, complete at 60. No alert. | 1 / 0 |
| Late | Pending at 59, missing and alerted at 60, complete-late at 75. | Unknown until 75, then 0 / 2 |
| Missing | Pending at 59, missing and alerted at 60, still missing at 120. | Unknown / unknown |
| Incomplete | Partial at 25 (state `incomplete`), duplicate at 45, alerted at 60, still incomplete at 120. | Unknown / unknown. Observed lower bounds stay at 0 hits and 1 miss from minute 25 through 120. |
| Repeated | Complete at 30, identical snapshot delivered again at 80. No alert. | 1 / 1 across both deliveries |

A hit is a failed test that selection included. A miss is a failed test that selection skipped. Passing tests contribute to neither count. Complete evidence requires a pass/fail result for every test in the fixture suite. Until then both final totals are JSON `null`, including when a partial snapshot already proves a lower bound. The checker counts each distinct failed test in the run once across deliveries. The observed lower bounds start at zero and can be reported before final totals are known. A null alert minute means no evidence-timeout alert has fired by that checkpoint.
