# Synthetic waste-window receipt

Issue #594 tests whether agreement on a subtotal can establish coverage of a requested interval. All bounds and durations are invented. The fixture treats the verified interval as an independent input and the control as a separately supplied interval and subtotal. It exercises receipt logic offline, with no production integration.

The fixed request is `[2026-04-01T00:00:00Z, 2026-05-01T00:00:00Z)`, exactly 30 UTC days. The verified interval is `[2026-04-08T00:00:00Z, 2026-04-15T00:00:00Z)`. Its synthetic durations sum to 42 seconds, matching the control for those seven days. The expected receipt preserves both intervals, reports `verifiedSeconds: 42` and `controlMatches: true`, and returns `completion: "withheld"` with `requestedSeconds: null`. The remaining 23 days are unknown. A separate complete fixture covers all 30 days and reconciles to 60 seconds.

From this folder on Node.js 22, run `npm test` for the named cases and `node receipt.mjs` to print the partial machine receipt as JSON. No installation is needed.
