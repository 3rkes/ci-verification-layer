# Offline coverage snapshot reader

Call Read with the original request context, independently discovered Expected values, and a channel from a trusted in-process synthetic fixture producer. The producer hands off an immutable, pre-normalized coverageinput.Evidence value and its measurement time. The caller supplies an inclusive earliest acceptable time. The reader compares the repository, full lowercase head SHA, runner, run, attempt, inventory ID, and sorted test IDs. Unknown paths require a full suite. Measured-empty coverage is valid.

The deadline must already exist and have at most three seconds remaining. Missing, invalid, stale, canceled, and late inputs return a typed reason and require the full suite. Validation allows at most 8,192 combined tests and path observations, and 1,024 bytes per identifier or path. Tests and paths must be unique and sorted within their respective lists. A successful read only supplies coverage evidence. This offline boundary makes no selection or skip decisions.

From the repository root run:

    (cd services/selection && go test -race ./snapshotread)
    .github/scripts/run-area-tests.sh services/selection services/model

All fixtures are synthetic Go values local to the tests.
