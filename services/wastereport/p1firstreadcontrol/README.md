# First read of a standalone P1 report

Read the two views below as a newcomer reviewing the invented repository
`paper-crane` for November 2026 UTC. Both views are handwritten examples.
Their labels and JSON representation apply only to this exercise.

## Text view

```text
Repository: paper-crane
Job starts: [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)
Traversal: partial (listing stopped at the page limit)
Observed job executions: 3
Timed among observed: 2/3
Priced among observed: 0/3
Observed job-seconds: 48
Observed retry job-seconds: 8
Full-window execution count: unknown
Full-window job-seconds: unknown
Actual billing: unknown
```

## JSON view

```json
{"repo":"paper-crane","start_inclusive":"2026-11-01T00:00:00Z",
 "end_exclusive":"2026-12-01T00:00:00Z","traversal":"partial",
 "reason":"page limit","observed_executions":3,"timed":"2/3","priced":"0/3",
 "observed_job_seconds":48,"observed_retry_job_seconds":8,
 "full_count":null,"full_job_seconds":null,"actual_billing":null}
```

## Offline reproduction

From the repository root, run the following in a POSIX shell with Python 3.
Read each view separately. For each, write down the repository and window,
what the seconds count, what the two fractions count, and which claims about
the month, the invoice and savings the evidence supports.

```sh
sheet=services/wastereport/p1firstreadcontrol/README.md
sed -n '/^```text$/,/^```$/{/^```/!p;}' "$sheet"
sed -n '/^```json$/,/^```$/{/^```/!p;}' "$sheet" | python3 -m json.tool
```

## Hand-authored answer key

Use this independent ledger to mark each answer. The invented listing stopped
after three executions. A first attempt took 40 seconds, its verified retry
took 8 seconds, and another first attempt had no finish time. None had price
evidence. Count job starts from November 1 midnight UTC inclusive to December 1
midnight UTC exclusive.

**Accept** “For paper-crane in that window, two of three observed executions
had durations. They account for 48 job-seconds, including 8 on a retry.”
The third execution stays in the denominator. The partial listing leaves the
monthly count unknown, and both incomplete listing and missing timing prevent
a monthly duration total. Zero of three had pricing evidence. The invoice is
unknown. There is no comparison showing which work could have been avoided.

**Reject** “The month took 56 seconds, 8 of which we saved, and it was free.”
Adding the retry twice inflates the subtotal. Summed job time also cannot
establish wall-clock time. Executing a retry supplies no evidence that its
duration was saved. Missing prices supply no evidence of zero charges.

For a one-view negative control, print the JSON again with only the billing
value substituted in memory:

```sh
sed -n '/^```json$/,/^```$/{/^```/!p;}' "$sheet" |
  sed 's/"actual_billing":null/"actual_billing":0/' | python3 -m json.tool
```

Expect the original text to pass and the changed JSON to fail even though
both still show 48 job-seconds. A numeric zero asserts a known charge.
This worksheet checks interpretation using synthetic evidence only.
