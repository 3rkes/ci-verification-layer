# Go test wrapper

Build with `go build -o /tmp/gotest .` in this module. In the customer's existing Unix CI job, replace the `go test -json` prefix with the binary and keep the same arguments and working directory. For example:

```sh
GOTEST_EVENTS="$artifact_dir/events.jsonl" GOTEST_REPO="$repo_id" \
GOTEST_HEAD_SHA="$commit_sha" GOTEST_RUN_ID="$run_id" \
GOTEST_ATTEMPT_ID="$attempt_id" /tmp/gotest -count=1 ./...
```

Supply a fresh artifact path per concurrent attempt in an existing private directory. The wrapper invokes Go once, forwards its output, and returns its exit status. Missing metadata or a reporting error leaves the tests running normally. A completed recording replaces the destination atomically, including when tests fail. Collect it locally after the command exits. Enable recording only for suites whose exact package and test names (including dynamic subtest names) are safe to share. Supply opaque CI identifiers and a lowercase full head SHA. Only exact test identities and result metadata enter the artifact.

Each JSON line represents a named Go terminal event, including subtests. Go pass, fail, and skip map to passed, failed, and skipped. Package failures still affect the exit code. The test ID joins the import path, a colon, and the exact Go test name. Native event time supplies UTC `observed_at`; elapsed seconds supply `duration_ms` rounded to the nearest millisecond. Malformed, oversized (over 1 MiB), or incomplete test observations withhold the artifact. A missing artifact means unavailable evidence.

An in-run repetition increments the one-based `test_attempt` for that exact ID. Assign a fresh `GOTEST_ATTEMPT_ID` for each CI invocation. To redeliver, resend the saved artifact with its original timestamps and attempt IDs.

Coverage is omitted. Even on a full run, a Go coverprofile aggregates execution across tests and cannot establish per-test paths. An empty coverage array would assert an independent measurement of zero paths.

From the repository root with Go 1.23 and a Python virtual environment active, run `.github/scripts/run-area-tests.sh plugins/gotest`. Its contract test builds the executable, captures one native invocation at a time, and validates every emitted fixture event using the shared Draft 2020-12 schema, format checks and consumer in `api/test_contracts.py`. Python dependencies are test-only.
