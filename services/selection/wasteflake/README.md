# Offline flaky-time attribution

Attribute consumes normalized test-events.v1 fields and independent occurrence-level classifications. The caller must bind validated observations and classifications to one exact job execution before calling the helper. Separate matrix jobs can share all seven event-key fields and require separate calls. The ledger groups by the exact seven-field key in api/README.md and retains each distinct payload. A conflict makes the key ineligible for attribution. Unknown classifications and missing measurements leave the report incomplete. KnownFlakyMS is an observed subtotal and is absent when no eligible measurement exists or the sum exceeds MaxInt64.

Run from the repository root with Go 1.23, GOPROXY=off and GOTOOLCHAIN=local:

    .github/scripts/run-area-tests.sh services/selection services/model
    (cd services/selection && go test -race -count=1 -v ./wasteflake -run '^Test(RetryAttribution|SubtotalBoundary)$')

Both passed locally with Go 1.23.12. The synthetic 8 ms failure delivered twice and separate 5 ms pass produce two occurrence keys. Without classification the subtotal is absent. Classifying only the failure produces 8 ms. Both conflict orders retain the failure. Missing identity and missing duration remain visible. Both arrival orders retain both failed occurrences at the exact int64 boundary and on overflow. Overflow yields an unknown subtotal and an incomplete report. These checks exercise offline accounting only. Live collection, classifier accuracy, production selection, billing and realized savings remain unverified.
