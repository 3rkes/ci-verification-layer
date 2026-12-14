# Synthetic runner interruption and test flakiness

From services/selection, run:

    go test -count=1 -v -run '^(TestFlakyPairAndRunnerRetry|TestRecoveryRequiresMatchingFailure)$' ./wasteinfrastructurefailure

Alpha fails for 17 seconds and passes for 11 seconds at the same synthetic revision. Only the failed occurrence contributes to flaky seconds. A further 13-second pass leaves the total at 17.

Beta loses a runner after 23 seconds and passes on its 7-second retry. The interrupted attempt contributes 23 infrastructure retry seconds and one unknown test outcome. Both canceled and absent outcomes yield zero flaky seconds. The second test checks a different revision, a different test and a preceding pass.

These are offline test-local attribution controls. Durations are fixture inputs and do not measure savings, billing, or selection performance.
