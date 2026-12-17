# Per-test coverage fixture producers

For #1534 and the #1471 handoff, reviewed at `4df7c99f5b6607dab0ec553f702341076e600842` on main.
**No authorized native measured export was identified for any runner.**
The merged Go tests model results for four runner labels. Only the pytest
case below also models per-attempt path delivery. Neither establishes
production coverage or permits a selection decision.

## Independent fixture expectations

Use [trust.json](../plugins/fixture-contract/trust.json) before reading any
rows. Pin repo `example/widgets`, checkout `head_sha`
`1111111111111111111111111111111111111111`, PR 17, inventory `inventory-7`,
decision `decision-7`, run `run-11`, run attempt `attempt-1` and the exact
runner in each row below. The synthetic SHA binds fixture records only.
It identifies no verified source tree or independent path oracle. Require independent checkout
verification for native evidence. Keep coordinator metadata outside
[test-events.v1](../api/test-events.v1.schema.json).

- A = `civ_11111111111111111111111111111111` (selected).
- B = `civ_22222222222222222222222222222222` (skipped by decision).
- The common terminal ledger requires A1 passed, B1 passed, B2 failed.
  Numbers denote `test_attempt` within the same run attempt. B2 remains
  a confirmed failure even though B1 passed.

Keep the two Go scenarios isolated. Both reuse `inventory-7` and the same
Go run binding, but the repeat control drops A and reverses B's outcomes.
Never combine their rosters, ledgers or events. Check each against its own
expectations in a separate test invocation.

[contract_test.go](../plugins/fixture-contract/contract_test.go) supplies
`rows` and `TestMissingFailedRetryByRunner`. Each subtest changes the
runner independently on the trusted scope, job and observations. All three
baseline rows omit `coverage`. No paths or measured-empty arrays are
expected on that baseline. Dropping B2 leaves the total unknown even when
both aliases appear.

[Integration CI](../.github/workflows/ci-integration.yml) specifies Go 1.23,
Node 22 and Python 3.12. The [offline contract](../plugins/fixture-contract/README.md)
uses Go 1.23 with race support and local tooling. These are configured
targets only. No local installation or native run was verified here.

| Runner | Merged offline test and expected coverage | Native per-test source | Smallest proposed Dot 3 fixture step and adoption gate |
| --- | --- | --- | --- |
| `jest` | Common ledger, all omitted. [summarize.cjs](../plugins/fixtures/jest-interruption/summarize.cjs) and [summarize.test.cjs](../plugins/fixtures/jest-interruption/summarize.test.cjs) check interruption and counts via [node --test](../plugins/fixtures/jest-interruption/package.json). | Missing. Node alone supplies no Jest measurement. | Add a Jest-labelled omission case to the offline join test. Before #14 acceptance require independent Jest discovery and assertion-attempt paths, including interrupted runs. |
| `vitest` | Common ledger, all omitted. The `vitest` subtest is the available contract entry point. | Missing. No approved Vitest runtime or coverage provider identified. | Add a distinct Vitest omission case with a foreign Jest delivery. Require Vitest's own inventory and attempt measurements for #14. |
| `go` | Common ledger, all omitted. Separately, [TestGoRepeatedExecutionRetainsEarlierFailure](../plugins/fixture-contract/go_repeated_execution_test.go) uses only B, B1 failed then B2 passed, package exit 1, both fields omitted. | Missing. The fixed JSON excerpt records outcomes. A package profile cannot assign paths to individual executions. | Assert omission on both `repeatedGoTrace` rows. For #15 require isolated measurements per execution and exit parity with direct Go JSON output. |
| `pytest` | Common baseline plus [TestCoverageStaysWithExactAttempt](../plugins/fixture-contract/attempt_coverage_test.go) with synthetic paths detailed below. [classify.py](../plugins/fixtures/pytest-xfail/classify.py) and [test_classify.py](../plugins/fixtures/pytest-xfail/test_classify.py) cover phase reports. | Missing native export. The [manifest](../plugins/fixtures/pytest-xfail/pyproject.toml) declares optional pytest >=7. Phase classification supplies no paths. | Reuse the existing synthetic join as a positive control. Require independent per-attempt measurement through setup, call and teardown before #13 acceptance. |

## Handoff boundary

`attempt_coverage_test.go` hard-codes both the synthetic pytest path
inputs and the expected join results. These strings test attribution only.
They provide no independent path oracle, native source tree, producer
export or actual coverage measurement.

In the pytest positive control expect A1 `["src/selected.py"]`, B1 `[]`
(measured empty), B2 `["src/retry.py","src/shared.py"]`. In
`TestForeignCoverageCannotFillMissingAttempt` and
`TestConflictingCoverageRemainsUnavailable`, B2 must omit the field.
Never fill it from a sibling, another run attempt or a conflicting delivery.

For an offline handoff, Dot 3 could serialize the test-only rows under
`plugins/fixture-contract/` and validate the unchanged schema. Keep the
ledger separate. Dot 2 should compare every ordinal and outcome first,
then exercise [Normalize](../services/selection/coverageinput/coverage.go)
with independently supplied binding, inventory and completeness flags.
Only the complete synthetic positive case with both flags true should
yield usable unions for A and B. Omission means unknown coverage.
A missing retry must fail the ledger check before normalization, since
alias presence alone cannot detect it.

Dot 2 and Dot 3 review fixtures and interfaces before any production or
cross-area work. Defer native producers and keep #1471's measured criterion
open. For each runner separately, require a verified full roster and tree,
schema-valid rows, measured paths and empty controls, missing and stale
attempt rejection, and unchanged ordered outcomes and exits with reporting
off, on and forced to fail. Preserve full-suite fallback on error, low
confidence or the three-second deadline. Native Action acceptance, rollout
and savings or miss-rate claims remain separate gates.
