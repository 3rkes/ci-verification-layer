# Offline GitHub Actions fixture

`action.yml` runs `advisory.sh`. The command compares supplied synthetic reports and, when `cli_fixture` is enabled, exercises the checked-out Go CLI against a loopback service owned by the fixture. The caller runs the ordinary suite from its normal checkout and uses its native exit status.

## Run locally

From the repository root:

```sh
python3 -I adapters/ci/action/test_entry.py -v
python3 -I adapters/ci/action/test_cli_fixture.py -v CLIActionTest.test_cli_handoff
```

For the component CI entry:

```sh
(
  cd adapters/ci/action || exit 1
  export GOWORK=off GOTOOLCHAIN=local GOPROXY=off
  go vet ./... && go test -race -count=1 -v ./...
)
```

The CLI fixture uses the installed Go toolchain, Git, Bash, and Python 3. It builds the repository CLI into a temporary directory with module and toolchain fetching disabled. The only endpoint is a fixture-owned server on `127.0.0.1`. The fixture sends the synthetic `changed.py` path and verifies the request before crediting a CLI result.

## What the controls check

| Case | Expected observation |
| --- | --- |
| Matched checkout and fixed selection response | The CLI emits the expected advisory selection. Both ordinary tests run. |
| Checkout differs from decision head | The command reports `unbound`. The comparison is incomplete. |
| HTTP 503 | The loopback service receives the expected request and the CLI emits its full-suite fallback. |
| Deadline | The loopback service withholds headers. The CLI must emit its own full-suite fallback before the harness timeout. |
| Unsupported fixture case or absent CLI input | The diagnostic is `unsupported` or absent. The ordinary suite still runs. |

The harness extracts the shell command from `action.yml`, supplies synthetic context, and follows it with `exec` of the ordinary two-test suite. It checks both test names and the native pass or fail status. In `example.yml`, `continue-on-error: true` applies to the advisory step and `if: always()` applies to the ordinary suite. No CLI output controls suite execution.

## Comparison evidence

The fixed decision would select `fixture/selected` and omit `fixture/omitted`. Pass all synthetic report deliveries in receipt order. Each identifies the tested commit, decision, run, and workflow attempt, and carries a terminal full-suite flag and rows of `[test ID, positive test-attempt number, outcome]`. Outcomes are passed, failed, error, and skipped.

`observed_misses` counts distinct omitted attempts with a matching observed failure or error. Redelivery counts once. A conflict or foreign delivery leaves comparison incomplete and preserves already observed misses from matching deliveries. Zero in an incomplete comparison means that no miss has been observed so far.

Comparison requires agreement among checkout HEAD, PR head, decision head, and workflow SHA, plus matching decision, run, and attempt identities on each report. The separate CLI diagnostic describes one synthetic request. A 503 or deadline on that request cannot erase a known miss in supplied reports.

## Execution evidence

| Path | Evidence |
| --- | --- |
| Earlier local and hosted component checks | The earlier component harness exercised `entry.py` using synthetic context. The earlier local CLI fixture invoked the repository binary separately. |
| Composite command with CLI fixture enabled | Verified locally: the manifest command exercised the real CLI in ten synthetic cases across matched, mismatched, 503, deadline, and unsupported inputs. The ordinary outcome was preserved for both native exits. Go vet and the component race suite passed. Native hosted execution is still unverified. |
| Native GitHub Actions job | `example.yml` is an inert review example. Native expression evaluation and execution through an approved trusted workflow remain unverified. |

The native example leaves the ordinary checkout in place. A PR merge checkout can therefore produce `unbound`. Trusted production decision and run binding, provider-backed observations, and production advisory publication remain open.
