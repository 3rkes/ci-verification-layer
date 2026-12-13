# Synthetic replay coverage ledger

From the repository root, print the ledger with
`node replay/coverageledger/ledger.js`. Run the offline golden and conflict checks
with `node --test replay/coverageledger/ledger.test.js`. Both use Node built-ins.
The parent replay package's default Node test discovery includes these checks.

Each fixture row contains runner, synthetic case ID, surveyed flag and assessment.
An unsurveyed case has a null assessment. Within surveyed cases, null means
assessment pending, `complete` means eligible, and any other nonblank string is
the exact exclusion reason. Surveyed equals eligible plus excluded plus unassessed.
Reasons are keyed by case ID within each runner. Identical rows count once per
(runner, case ID). Conflicting copies fail the report in either order.

The assessments are authored inputs. These checks exercise accounting only.
They establish no real-history coverage, measured savings, miss rate or readiness.
