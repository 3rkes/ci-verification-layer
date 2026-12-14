# Cached results and current execution

From services/selection, run:

    go test -count=1 -v ./wastecachedexecution -run '^TestCachedVersusNewExecution$'

The runner independently observed 17 seconds for job-A/test-A/attempt-1.
A cache receipt for job-B/test-B/attempt-2 carries an old duration of 83
seconds. The 41-second row for job-C/test-C/attempt-3 has only a cache hint.
Together they contribute 17 observed seconds, including after identical
redelivery. Changing any one runner key leaves the execution unverified.

These synthetic records contain neither a savings baseline nor a suite
roster. Savings and full-suite coverage remain unknown. All code is test-local.
