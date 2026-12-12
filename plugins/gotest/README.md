# Go test wrapper

Build with `go build -o /tmp/gotest .` in this module. In the customer's existing Unix CI job, replace the `go test -json` prefix with the binary and keep the same arguments and working directory. For example:

```sh
GOTEST_EVENTS="$artifact_dir/events.jsonl" GOTEST_REPO="$repo_id" \
GOTEST_HEAD_SHA="$commit_sha" GOTEST_RUN_ID="$run_id" \
GOTEST_ATTEMPT_ID="$attempt_id" /tmp/gotest -count=1 ./...
```

Supply a fresh artifact path per concurrent attempt in an existing private directory. The wrapper invokes Go once, forwards its output, and returns its exit status. Missing metadata or a reporting error leaves the tests running normally. A completed recording replaces the destination atomically, including when tests fail. Collect it locally after the command exits. Use opaque CI identifiers and test names suitable for sharing. Only exact test identities and result metadata enter the artifact.

Each JSON line represents a named Go pass, fail, or skip, including subtests. Package failures still affect the exit code. Identity is the import path, a colon, and the exact Go test name. For idempotent consumption, key by repo, head SHA, run ID, attempt ID, runner, test ID and one-based occurrence within that test (for example with `-count=2`). Reuse the attempt ID for artifact redelivery and assign a different ID for a new CI attempt. Malformed and oversized lines (over 1 MiB) are ignored.

Coverage is absent, meaning unknown. Even on a full run, a Go coverprofile aggregates execution across tests and supplies no independent per-test attribution. The wrapper neither copies the package profile into results nor reruns tests.

Run `go vet ./...` and `go test -race ./...` here and in `testdata/fixture`. The local contract check `TestFixtureContract` exercises the executable, verifies every provisional field, exact identities, repeated occurrences, retries, distinct attempts, and passing/failing exits with and without a writable report. Once issue #1 lands, reconcile field names, enums and event keys and validate these fixture artifacts against the approved test-events.v1 schema.
