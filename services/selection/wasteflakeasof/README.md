# Synthetic flake classification at capture

This test-only fixture uses team-authored occurrences and independently dated classification revisions. The fixed report capture is 2026-01-10 12:00 UTC. The original failure ended at 10:00 with missing duration. Its passing retry ended at 11:00 with an observed duration of zero. Both rows remain visible in every case.

The 11:59 in-scope revision labels the failure flaky. A correction available at 12:01 first labels it non-flaky in the 12:01 report. Missing evidence, evidence expired at capture, and a revision for another repository each yield unknown. The retry always has unknown classification. Each revision applies only to its repository, run, test and attempt. Expiry is exclusive. These fixture-local expectations do not establish a reporting contract.

From the repository root run:

    .github/scripts/run-area-tests.sh services/selection services/model
    (cd services/selection && go test -race -count=1 -run '^TestClassificationAtCapture$' -v ./wasteflakeasof)

Hosted selection package: github.com/3rkes/ci-verification-layer/services/selection/wasteflakeasof.
