# Independent key from synthetic job records

These stipulated input facts determine the expected answers without using report output. Each column describes the complete attribution evidence for that case within the observed sample.

| Job | Elapsed job-seconds | A | B |
| --- | ---: | --- | --- |
| Pine | 32 | verified first | verified first |
| Elm | 18 | unverified | verified first |

1. **Total elapsed job time:** A = 50 seconds and B = 50 seconds. Both rows are timed in both cases, so add 32 + 18 regardless of attempt attribution.
2. **Exact retry time:** A = unknown and B = 0 seconds. In A, Elm as a first attempt would yield 0 retry seconds, while Elm as a retry would yield 18. Either fits the records. In B, both rows are verified first attempts, leaving an empty retry subtotal of exactly zero.

Scoring is per case and per question. A numeric zero for A fails question 2 even though zero is possible. An unknown total for A fails question 1 even when its retry answer is correct.
