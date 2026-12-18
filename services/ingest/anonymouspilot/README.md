# Anonymous pilot rehearsal

Run `npm test` here with Node 22+ and the repository adapter fixtures in place.
No install, network transport, storage, credentials or production entry point.
The test calls `createLedger()(plan, responses)` using synthetic data only.
Reuse the same returned function across callers for one exercise. Its slot
closes on the first admitted pilot, including failure. There is no expansion
path. A later pilot requires separate authorization, verified team-only
destination access, coverage review and shared accounting. Fixture flags
simulate those checks and cannot verify a real destination.

## Adapter specification only

Only direct anonymous public GETs under `/repos/{owner}/{repo}` would qualify.

* `/actions/runs?per_page=100&page={n}` discovers run IDs and attempt counts.
  Include older runs and enumerate every attempt from 1 through that count.
  A created-time filter alone misses later reruns. Require a complete older
  inventory back to history exhaustion or independently proven coverage.
* `/pulls?state=all&sort=updated&direction=desc&per_page=100&page={n}`
  includes older PRs. Use numeric identity only for linkage. Do not infer
  absence from creation date or missing links.
* `/actions/runs/{run_id}/attempts/{attempt_number}/jobs?per_page=100&page={n}`
  supplies attempt-specific jobs. Select starts in
  [2026-11-18T16:55:00Z, 2026-12-18T16:55:00Z) UTC. Never round into range.

Start each listing at 1. Require contiguous pages, stable totals and confirmed
termination. Follow only matching next-page shapes. Mark caps, ambiguous links,
unavailable history and truncation incomplete. No redirects, alternate origins,
IP switching, credential fallback, source, logs, artifacts, commits or execution.

## Simulation boundary

The reviewed scope lists expected attempts with an explicit older flag.
Runs, pulls and older discovery are synthetic page receipts, followed by one
page stream per scoped attempt in order. The adapter owns provider parsing
and the job allowlist (numeric parent and job keys plus UTC creation, start
and completion). Only those normalized jobs and fixed accounting/status fields
leave the call. The ledger retains two scalars. Caller-owned fixtures stay
in memory and are never logged or persisted. Completeness concerns only this
script and scope, never real coverage, savings or misses.

Supply current shared limit and remaining pairs for repository, team and
origin after other consumers. Reserve the ceiling of one fifth of each limit.
Charge every scripted attempt including discovery, repeated pages and failures.
New shared observations can only tighten the minimum. Stop on uncertainty,
denial, throttling or any failed attempt. No automatic retry or reset. At most
three quota windows may be planned for a later pilot. This rehearsal spends
only the supplied snapshot and never borrows from future windows.
