# Immutable miss receipt fixture

Compare a receipt.v1 snapshot with an already normalized miss.v1 occurrence from the shared API examples. The snapshot contains the decision and full event identity, PR and observation time. Attribution and flaky classification belong to the occurrence and may evolve independently. Each comparison returns match or conflict and leaves the known miss intact.

From the repository root run `npm_config_offline=true .github/scripts/run-area-tests.sh services/safetynet/receiptfixture`. Local Node v24.22.3 discovered the package manifest and reported 14 tests, 14 passed, 0 failed, 0 skipped. The shadow workflow uses Node 22 and discovers this manifest under services/safetynet. This synthetic check covers receipt equality only. Linkage, attribution, hosted CI results and production measurements are outside the fixture.
