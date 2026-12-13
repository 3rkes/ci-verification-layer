# Synthetic occurrence and duration coverage

All inputs and measurements are synthetic. Four distinct occurrences have explicit classification and timer evidence. The two classified occurrences measure 10 s and 0 s. The unclassified 90 s occurrence contributes only to observed duration. The fourth occurrence has no classification evidence and no timer.

Expected coverage is 2/4 classified occurrences and 10/100 observed seconds classified. Complete-duration share is unknown because one timer is missing. The suite rejects a 100/100 classified result, a numeric complete share for the mixed pool, and any count or duration change after identical redelivery.

A verified zero timer yields one measurement, zero observed seconds, and an undefined share (zero denominator). An unknown timer yields zero measurements and an unknown share. With only the three measured rows the complete share is 10/100.

From the repository root, run the offline fixture:

```sh
(cd services/selection && go test -race -count=1 -v -run '^TestOccurrenceVsDurationCoverage$' ./wastedurationcoverage)
```
