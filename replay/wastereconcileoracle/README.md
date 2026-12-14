# Synthetic waste-report reconciliation oracle

Each page lists job IDs and measured seconds for one synthetic report. The first page has four jobs, three timed, totaling 120 + 0 + 75 = 195 seconds. The second has three jobs, all timed, totaling 90 + 0 + 45 = 135 seconds.

Together the pages contain five distinct jobs. Build (120), lint (verified 0) and e2e (45) give timed coverage of 3/5 and an observed subtotal of 165 seconds. Docs has no duration. Unit has conflicting durations of 75 and 90 seconds. Both remain on the roster and neither contributes measured seconds. Replaying either value cannot resolve the conflict. An optional illustrative estimate of 30 seconds (two modeled 15-second intervals) is reported separately.

From the repository root run `(cd replay && npm test)` offline. Node discovers the named cases `synthetic partial overlap forward`, `synthetic partial overlap reverse` and `synthetic modeled seconds remain separate from observed and unknown`. Hosted execution evidence belongs to the PR's shadow check.

This local fake covers arithmetic for normalized synthetic rows in one report. It does not exercise provider pagination, production services or real PR histories. Issue #44 remains the prerequisite for shadow use or selection savings.
