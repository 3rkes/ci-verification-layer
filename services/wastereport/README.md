# Waste report accounting

Call `Build(ctx, reader, repoID, window, rates)` with a provider-neutral
ListJobAttempts v1 reader. RecentWindow selects thirty days. Longer reports
chain adjacent requests of up to 31 days. A job belongs to the UTC window
containing its observed start, including the lower endpoint and excluding the
upper endpoint. Its entire duration counts, including execution after the
upper endpoint and retries of older workflows.

The report records each traversal's state, reason and last successful
checkpoint. When listing_complete is false, **all subtotals are partial**.
Candidates without starts stay outside window counts. Unknown starts reduce
coverage; explicit unrun jobs have no observed execution. Exact redelivery
counts once. Consistent later observations can complete missing facts.
Conflicting identities are quarantined and counted. Only completed attempts
with ordered timestamps contribute elapsed time and per-job ceiling minutes.

Each known rate is a versioned price per modeled minute in millionths of the
stated currency. The known subtotal includes only priced, measured jobs. A
total estimate requires complete coverage, timings and prices. Actual billed
cost is always unknown from this interface.

Run `go test ./...` in this module within the repository checkout. The local
30-day hand-checked fixture measures 286 seconds, 7 modeled minutes and
USD 0.054. The contract tests read the shared synthetic fixtures directly from
`api/history/`. The transcript measures 63 seconds and 3 modeled minutes,
with USD 0.024 priced and two timings insufficient. The created-window gap
has zero observed rows and partial coverage because an older run can retry
inside the window.
