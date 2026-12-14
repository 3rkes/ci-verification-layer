# Independent observed-work denominator

From `services/selection`, run:

```sh
go test -count=1 -v -run '^TestIndependentObservedWork$' ./wastetestledgerequality
```

The fictional roster freezes five job attempts and their individual durations independently of classification. Of 35 observed seconds, 4 are flaky only, 6 unrelated only and 8 have both labels. Their union is 18 seconds. The remaining 17 comprise 10 explicitly uncategorized seconds and 7 unknown seconds whose classification cites the wrong attempt. A separate 90-second claim has no observed job. The negative case substitutes the other attempt while preserving the 35-second total and requires reconciliation to reject the roster.

These seconds describe synthetic observed work. They provide no billing or savings estimate.
