# Offline source-screening audit for #44

Design review for [#643](https://github.com/3rkes/ci-verification-layer/issues/643). Both records below are synthetic. A pass means the candidate clears the four fixture checks. Admission to the [#44 recorded replay cohort](https://github.com/3rkes/ci-verification-layer/issues/44) requires additional evidence.

## What to count

Keep the repository survey, PR screen and replay cohort separate.

| Count | Unit and rule |
| --- | --- |
| Screened repositories | Count each distinct repository reviewed once, including any that yielded no candidate PRs. Keep the survey roster because PR rows alone cannot recover those repositories. |
| Screened PRs | Count each distinct `(repository, PR)` with a screened candidate once. Preserve every candidate's run, workflow attempt, report and failed checks. |
| Fixture-eligible PRs | Count a screened PR once if at least one candidate independently clears all four checks. Never combine partial candidates to make a pass. Keep rejected attempts visible even when another passes. |
| Recorded replay cohort | Count distinct PRs with verified recorded evidence suitable for both comparison arms. Break out runner coverage and deduplicate PRs across runners for the overall total. Synthetic cases contribute nothing. |

The [source fixture](../rejectionfixture/fixture.js) counts PRs. The [coverage ledger](../coverageledger/README.md) separately counts cases by `(runner, case ID)`. Within each runner, surveyed equals eligible plus excluded plus unassessed. An unsurveyed case stays outside that sum. Identical copies count once and conflicting copies invalidate the ledger.

Keep each ledger assessment verbatim. In the [ledger fixture](../coverageledger/fixture.json), Jest A appears twice and counts once as `complete`. Jest B has `missing test durations` and Vitest A has `head SHA mismatch`. Pytest C is unsurveyed and Go D is surveyed but unassessed. These are separate examples. The source candidates below have no runner label, so do not assign them to these ledger cases or translate their failed checks into a single reason.

## Hand-check two synthetic candidates

Read `candidate` and `evaluate` in the [source fixture](../rejectionfixture/fixture.js) alongside the [first two tests](../rejectionfixture/fixture.test.js). Take the first test's record and apply the second test's four edits only to the second record. Both refer to `synthetic/example`, workflow attempt 1, report `suite.json` and test `unit/example`. The expected tree is 40 copies of `a`.

| Check | PR 1, run 101 | PR 2, run 102 |
| --- | --- | --- |
| `public-marks` | Repository and report both marked public. Pass. | Repository marked public, report marked false. Fail. |
| `tested-tree` | Tested tree is 40 copies of `a`, matching the expected tree. Pass. | Tested tree is 40 copies of `b`. Fail. |
| `independent-inventory` | The `suite-manifest` lists the sole observed test exactly once. Pass. | Inventory source changed to `result-file`. Matching test names cannot establish independence. Fail. |
| `original-retry-proof` | Two attempts expected. Attempt 1 failed with duration 2 and attempt 2 passed with duration 1. Both are present. Pass. | Two attempts still expected. Removing the first observation leaves only passing attempt 2. Fail. |

PR 1 has `failed = []`. Keep the original failure alongside the passing retry. A miss determination also requires evidence that a selector skipped the failed test.

PR 2 has `failed = ["public-marks", "tested-tree", "independent-inventory", "original-retry-proof"]`. Keep all four reasons against run 102. The absent first outcome remains unknown to a reviewer of that record alone.

For this two-record survey, the repository set is `{synthetic/example}`, the screened PR numbers are `{1, 2}` and the fixture-eligible set is `{1}`. That gives **1 repository, 2 screened PRs, 1 fixture-eligible PR and 1 excluded PR**. Four failed checks describe one exclusion. Neither record enters recorded replay.

## Evidence still missing

The fixture supplies invented marks, tree identities, inventory and attempt counts. It cannot verify public availability, report provenance, the actual tested revision or completeness of a real suite and retry history. The [fixture limitations](../rejectionfixture/README.md) also leave recorded replay integration unverified.

For #44, the outstanding evidence includes a reproducible survey of 2–3 active repositories per launch language group and at least 500 eligible recorded PRs across TS/JS, Python and Go. A reviewer needs source and capture date, PR range, redistribution constraints, exact base/head and changed paths, binding from tested tree to run attempt and report, independent inventory, stable test and observation identities, original outcomes, retries, durations and any available coverage. Record gaps explicitly.

Both arms must use the same verified evidence and include reasons for skips. Preserve every confirmed missed failure, including a failure followed by a passing retry. Compare occurrence identities because equal totals can conceal a new miss. An incomplete comparison cannot support a rate. See the [replay contract](../README.md) and [decisions D6, D9, D11 and D15](../../docs/decisions.md).

This inspection establishes no measured savings, miss rate or readiness for shadow use. It leaves #44 open.
