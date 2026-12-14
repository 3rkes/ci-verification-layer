# Synthetic count reconciliation

Run from the repository root:

    npm_config_offline=true .github/scripts/run-area-tests.sh services/shadow/reconcilefixture

The manifest runner discovered this package and reported 5 tests, 5 passed,
0 failed, 0 skipped. The shadow workflow uses the same runner on the full area.
This fixture compares already-bound occurrence tuples and evaluated PRs for
one synthetic repository and window. A null denominator means the PR inventory
is incomplete. Results cover local accounting only.
