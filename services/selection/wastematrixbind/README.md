# Synthetic matrix-job attribution

This test-only oracle joins coverage to an exact test occurrence. Both jobs share the alias, tested head and tree, run, attempt and ordinal. Only the initial failure in exec-801 receives evidence. Its passing retry and the passing occurrence in exec-802 retain unknown coverage. A missing binding leaves the line count and completeness unknown. The two cases independently exercise an observed zero with partial evidence and three lines with complete evidence.

From the repository root, run `.github/scripts/run-area-tests.sh services/selection services/model`. From `services/selection`, run `go test -race -count=1 -v ./wastematrixbind -run '^TestMatrixJobIdentity$'`. The hosted selection package is `github.com/3rkes/ci-verification-layer/services/selection/wastematrixbind`.
