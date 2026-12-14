# Parallel job time in a fixed window

This manual acceptance worksheet uses one synthetic repository and the claimed UTC window [2030-01-01 00:00:00, 2030-01-01 00:10:00). Each row is a distinct job in synthetic run R, attempt 1. Start and end are seconds after midnight. Each interval includes its start and excludes its end.

| Job | Start | End |
|---|---:|---:|
| A | 0 | 480 |
| B | 60 | 540 |
| C | 120 | 600 |

## Offline reproduction

1. Subtract each start from its end, then sum the three durations. Separately subtract the claimed window endpoints.
2. Cross-check by marking every start and end on a timeline. For each successive span multiply its width by the number of active jobs, then sum. Count each occupied span once for elapsed coverage.
3. Evaluate both evidence cases below with the same rows, measured durations and endpoints. In both cases retention is verified and current parents and their jobs are exhaustively enumerated. In the partial case enumeration of older parents whose retries could start inside the window is unverified. In the complete case an independent exhaustive enumeration of those parents and their attempts finds zero further qualifying jobs.

## Expected results

Each job contributes 480 seconds. The timeline gives an independent check: widths 60, 60, 360, 60 and 60 seconds have multiplicities 1, 2, 3, 2 and 1. This yields 1,440 observed job-seconds (24 job-minutes) over 600 occupied seconds. The claimed interval stays ten minutes in both cases.

| Evidence case | Observed jobs | Measured jobs | Observed job-seconds | Full-window jobs | Full-window job-seconds |
|---|---:|---:|---:|---:|---:|
| Partial | 3 | 3 of 3 | 1,440 | unknown | unknown |
| Complete | 3 | 3 of 3 | 1,440 | 3 | 1,440 |

Reject either case if the reported observed sum is capped at 600 seconds or the window is extended to 24 minutes. Reject a full-window value of 1,440 in the partial case even though every observed row is measured and jobs occupy the entire window. Reject an unknown full-window duration in the complete case. These checks concern measured execution time only.
