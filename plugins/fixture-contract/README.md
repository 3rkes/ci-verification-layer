# Offline reporter acceptance fixture

From the repository root, using Go 1.23 and the race toolchain, run:

```sh
GOPROXY=off GOTOOLCHAIN=local bash .github/scripts/run-area-tests.sh plugins/fixture-contract
```

`trust.json` is the independently supplied synthetic coordinator and native-run record. It binds one PR, checkout SHA, repository, runner, inventory, decision, run and run attempt. The catalog records the exact registered aliases and decision partition. The terminal ledger records each native attempt and its outcome. `job`, `collected` and `rows` supply the inputs under comparison. Coordinator fields stay outside the v1 events.

The complete example has two passing rows and one failed second attempt on the skipped alias. Dropping only that failed row leaves both aliases represented and the total unknown. Dropping the selected pass leaves the confirmed failure visible. A conflicting observation makes the total unknown in either delivery order. Only a failure corroborated by the independent ledger qualifies as a confirmed occurrence. Identical delivery counts once. A separately registered third errored attempt counts again. Totals use a pointer so unknown and measured zero remain distinct.

The fixture checks the independent ledger before comparing observations. Every catalog alias needs at least one terminal outcome, and its ordinals must cover exactly 1 through its last attempt without duplicates. An invalid outcome, unsupported event version, missing case, gap or contradiction withholds the total. A contradictory ordinal cannot confirm a miss, even if one of its outcomes matches the reporter. Independently corroborated occurrences at other ordinals remain visible. The missing-failed-retry control runs with pytest, Go, Jest and Vitest labels, including a foreign-runner negative control for each. Its acquisition, authenticity, native ordering, schema validation, and producer behavior require independent checks. The coverage control checks the wire difference between omitted coverage and `[]`. The exit controls compare synthetic status and ordered attempts. They do not execute a runner.

## Adoption checks

For #13, run the pytest fixture with reporting disabled, enabled and forced to fail. For #14, run those three modes independently in Jest and Vitest. For #15, compare direct `go test -json` with the wrapper in normal and forced reporter-failure modes. Use the runner's supported retry mechanism or document where native retry evidence is unavailable.

For each implementation:

- Check the actual checkout, complete collected catalog and immutable job binding against independent trusted inputs. Verify exact case resolution for each alias and rejection of an unregistered alias, stale decision, and stale run attempt.
- Capture native exit status and ordered case attempts independently in each mode. Compare a terminal failure and a failure followed by a passing retry wherever supported. Exercise reporter fallback with both successful and failing native exits.
- Validate actual exported rows against `api/test-events.v1.schema.json`. Inspect every verification-owned output for selector or mapping disclosure. Check measured-empty per-test coverage on a measured full run and field omission when evidence is unavailable.
- Withhold one expected attempt after every case has a passing row. Verify an unknown total. Redeliver identical and conflicting rows in both orders, retain independently confirmed occurrences, and require a fresh binding on rerun.

These synthetic checks establish neither measured savings nor a production miss rate.
