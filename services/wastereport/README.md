# Waste report accounting core

The report consumes normalized CI job metadata through a read-only
`HistoryReader`. It does not fetch provider-specific endpoints, run jobs, or
need credentials. The caller supplies an explicit evaluation time and can
request any window of at least 30 days. The cohort is based on workflow creation
time, including the start and excluding the end in UTC; execution completed
after the cutoff is shown as unfinished, not counted as zero.

For each completed job with valid timestamps, the report records the exact
observed execution duration and rounds that job's duration up to a whole
minute. It includes distinct attempts and counts duplicate identical rows only
once. Concurrent jobs contribute their own durations rather than one wall-clock
span. Queue time does not count. Explicitly unrun jobs are distinct from
unfinished jobs and rows with insufficient evidence. Failed reads return an
error, not a misleading partial estimate.

The optional rate table supplies a currency, version and rate for each normalized
runner class, in millionths of a currency unit per rounded job minute. The
report keeps each rate and result traceable and excludes unknown classes from
the known subtotal. It makes no invoice claim: rates, included quotas, provider
multipliers, timestamp resolution and provider-specific rules can differ.

The fake fixture in `testdata/hand_checked.json` uses overlapping jobs,
an exact-minute job, one repeat, and one rerun. Its arithmetic is recorded in
`TestHandCheckedHistory`. Run `go test ./...` without credentials or network APIs.
