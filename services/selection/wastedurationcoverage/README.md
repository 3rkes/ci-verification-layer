# Synthetic occurrence and duration coverage

All inputs and measurements are synthetic. The mixed fixture contains four distinct occurrences. The two classified occurrences measure 10 s and 0 s. The unclassified 90 s occurrence contributes only to observed duration. The fourth occurrence has no classification evidence and no timer.

Expected coverage is 2/4 classified occurrences and 10/100 observed seconds classified. Complete-duration share is unknown because one timer is missing. The suite rejects a 100/100 classified result, a numeric complete share for the mixed pool, and any count or duration change after identical redelivery.

A verified zero timer yields one measurement, zero observed seconds, and an undefined share (zero denominator). An unknown timer yields zero measurements and an unknown share. With only the three measured rows the complete share is 10/100.

For three distinct occurrences, conflicting verified timers of 10 s and 30 s on the first classified occurrence leave its duration unknown in either delivery order. The classified zero and unclassified 90 s remain measured. Both orders give 2/3 classified occurrences, two measured occurrences, 0/90 classified observed seconds, and unknown complete-duration share. Replaying the identical 10 s instead gives three measured occurrences and a complete share of 10/100.

From the repository root, run the offline fixture:

```sh
(cd services/selection && go test -race -count=1 -v -run '^TestOccurrenceVsDurationCoverage$' ./wastedurationcoverage)
```
