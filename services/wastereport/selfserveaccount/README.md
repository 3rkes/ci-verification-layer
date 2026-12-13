# Self-serve job-minute accounting

From this directory, run the standalone synthetic report and its offline checks
with Go 1.23 (standard library only).

    GOWORK=off GOTOOLCHAIN=local GOPROXY=off go run . fixtures/history.json fixtures/allocations.json
    GOWORK=off GOTOOLCHAIN=local GOPROXY=off go test -count=1 -v ./...

The two local snapshots describe the same fictitious repository and explicit UTC
window [November 1, November 3, 2026). History rows use the fields and identity
from docs/history-design.md. The local fixture envelope records day coverage
independently of job timing. A missing day entry means unknown coverage.
Allocations are a separate hand-authored inventory of whole jobs with known
attribution. Setup is fixed work, suite is assigned work, and unmatched measured
jobs are unassigned. These labels describe this fixture only and express no
judgment about which jobs could have been skipped.

Hand reconciliation: setup runs for 120 seconds alongside the 300-second suite.
The first misc job contributes 90 seconds, even though its record appears twice.
Its second attempt starts inside the window and contributes all 60 seconds,
including the 30 after midnight. The next job starting at the exclusive end
contributes nothing. Thus unassigned work is 150 seconds (5/2 minutes) and the
observed subtotal is 570 seconds (19/2 minutes). The unknown end time and
partial second day each independently prevent a full-window total.

Minute outputs are exact rational strings. Inputs support UTC timestamps through
microsecond precision. The observed buckets count only measured job executions.
Zero in a bucket describes the measured subset. Unknown full-window minutes
and unknown cost are JSON null. Identical replay is idempotent, compatible
observations coalesce and conflicting identities are counted separately.

Tests also read the independent committed api/history/transcript.json snapshot:
the two measured jobs contribute 61 + 2 seconds and two durations are missing
or reversed. No allocations are supplied in that check. The tests establish
fixture arithmetic, evidence handling and start-window attribution. They do
not establish source completeness, production readiness, performance on real
30-day history, actual billing, avoidable work or realized savings. No prices,
provider calls, production storage or selection model are used. Issue #44
continues to gate shadow mode and selection savings.
