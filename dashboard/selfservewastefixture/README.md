# Self-serve GitHub Actions waste report fixture

From the repository root, using Node 22.6+ with built-in type stripping:

    node --experimental-strip-types dashboard/selfservewastefixture/report.ts
    node --experimental-strip-types --test dashboard/selfservewastefixture/report.test.js

Append complete, empty, partial or unavailable to the first command to inspect one window.
The report reads only the committed synthetic api/history/transcript.json. It uses the
terminal complete page sequence, a synthetic exhaustive empty traversal, the first
page followed by truncation, and an immediate denied ending, respectively.

Coverage counts describe distinct job executions. Complete discovery still has two
unknown durations. The fixture prices only measured Linux executions, rounding each
up to whole minutes under the transcript's synthetic v1 rate. The denominators
beside timing and pricing refer to observed jobs. A denied read observed zero rows
and leaves the window count unknown. A proved empty traversal establishes zero.

The CLI tests check rendered values, distinct retry and duplicate handling, missing
and reversed timings, partial coverage, empty versus denied, and invalid input.
They exercise fixed snapshots only. Provider discovery,
live 30-day accuracy and report latency are outside this fixture. Job timings alone
cannot establish test relevance, billing, or savings. Issue #44 gates shadow mode
and selection savings.

Equal redeliveries count once. Compatible updates can fill missing facts. Conflicting
facts quarantine that attempt for the traversal, even after a replay or a complete
terminal page. Observed seconds then cover only independently timed attempts. The
window denominator is unknown and the modeled subtotal is unverified. Regression
tests exercise timing and terminal-status conflicts in both delivery orders.
