# Offline GitHub Actions fixture

The composite Action emits an advisory `comparison` for two repository-owned synthetic tests. The fixture decision would select `fixture/selected` and omit `fixture/omitted`. The ordinary job runs both.

## Run the fixtures

From the repository root, run the four Action harness cases and the real CLI handoff case directly:

```sh
python3 -I adapters/ci/action/test_entry.py -v
python3 -I adapters/ci/action/test_cli_fixture.py -v CLIActionTest.test_cli_handoff
```

To exercise the same cases through the Go test entry used by component CI, run this block from the repository root:

```sh
(
  cd adapters/ci/action || exit 1
  export GOWORK=off GOTOOLCHAIN=local GOPROXY=off
  go vet ./... && go test -race -count=1 -v ./...
)
```

The fixtures use Git, Bash, Python 3, and the local Go toolchain. The CLI case builds `ci-select` from this checkout and sends a synthetic changed-path request to a server on `127.0.0.1`.

## Why the suite keeps its exit status

The harness runs the advisory shell command from `action.yml`, then uses `exec` to run `fixture_suite.py` from the tested worktree. A comparison error cannot skip the suite. The harness checks that both named tests ran and that the job returned the suite’s native status. The CLI case checks both `0` and `1` after an HTTP 503 and after a decision for a different checkout. The inactive `example.yml` expresses the same intent with `continue-on-error: true` on the advisory step and `if: always()` on the ordinary suite step.

## Evidence for issue #12

| Execution path | Evidence |
| --- | --- |
| Local Action harness | Four synthetic cases exercise the `entry.py` shell command with fixture-supplied context. They cover checkout and report identity, duplicate and conflicting deliveries, missing evidence, and the comparison deadline. |
| Local real CLI handoff | The repository-built CLI emits a full-suite instruction on HTTP 503. On a successful loopback response it emits the expected narrowed decision. The harness then tests a different checkout and reports an incomplete comparison. Local vet and race tests passed. |
| Hosted component fixture | The verified hosted harness ran the `entry.py` command with synthetic context. Its scope is the component harness. |
| Shipped CLI in a native Actions workflow | Unverified. The current `action.yml` invokes `entry.py`. CLI packaging and a hosted workflow that invokes the Action with GitHub-evaluated expressions remain outstanding. |

## Interpreting a comparison

Pass all synthetic deliveries in receipt order. Each report identifies the tested commit (`head`), decision (`decision`), run (`run`), and workflow attempt (`attempt`, a string). It carries a `terminal_full` flag and event rows of `[test ID, positive test-attempt number, outcome]`. Outcomes are `passed`, `failed`, `error`, and `skipped`.

`observed_misses` counts distinct omitted test attempts with an observed failure or error in a matching report. Duplicate deliveries count once. A conflicting outcome or foreign delivery makes the comparison incomplete and preserves any miss already observed in a matching delivery. For example, `comparison_complete: false` with `observed_misses: 1` records one known miss even though the total is unknown. With incomplete evidence, zero means no miss has been observed so far. A complete fixture comparison requires matching identities, consistent evidence, a terminal full-suite report, and an executed outcome for each test before the deadline.

The remaining integration input is trusted context linking the decision ID and head to the actual tested commit, workflow run ID, and run attempt. The CLI response itself carries no such binding. The fixture checks that Git `HEAD`, the PR event head, the decision head, and the workflow SHA agree, then checks each report against the decision and run identities. Leave the ordinary job on its normal checkout. If it tests a merge commit while the decision names the PR head, comparison stays incomplete.

Production composition of the Go CI interface, provider-backed revision-bound diffs and run results, and advisory check publication also remain open.
