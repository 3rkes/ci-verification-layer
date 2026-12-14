# Standalone P1 report wording · synthetic acceptance worksheet

The two excerpts describe the same observed sample. All durations and attempt records are invented. The unit is job-seconds summed across observed jobs. Neither excerpt makes a full-window claim.

## Candidate report excerpts

**A** — The two observed jobs used 50 seconds of job time in total. Retry time is unknown. One job has no verified attempt record, so we cannot tell how much of the total came from retries.

**B** — The two observed jobs used 50 seconds of job time in total. Retry time was 0 seconds. Both jobs were verified as first attempts.

## Comprehension questions

1. What total job time does each excerpt report for the observed sample? Give A and B in seconds.
2. What exact retry time does each excerpt establish for that sample? Give A and B as a number of seconds or “unknown.”

## Offline reproduction

From the patched repository root, read the excerpts and questions first.

~~~sh
sed '/^## Offline reproduction/,$d' services/wastereport/p1unknownretrywording/worksheet.md
~~~

Record four answers before opening the independent key. Then display the synthetic inputs and key.

~~~sh
cat services/wastereport/p1unknownretrywording/key.md
~~~

Sum the durations in each case. For any unverified attempt, work out the retry subtotal under each possible attribution. Compare the resulting answers with the four recorded answers. Accept the wording only if all four agree. This is a desk review of draft copy. It supplies no provider measurements or customer comprehension results.
