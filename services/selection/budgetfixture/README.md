# Synthetic selection work budget

From the repository root, run the fixture with Go 1.23:

    (cd services/selection && go test -count=1 -v ./budgetfixture)

Run the selection area checks with:

    .github/scripts/run-area-tests.sh services/selection services/model

Each request has three fixed in-memory inputs: 8 changed paths, 128 coverage edges and 32 test candidates. A stage visits each of its records once. The largest complete run starts three stages and visits 168 records. These counts describe this fixture only.

Stages advance a fake clock by 2, 3 and 1 milliseconds respectively. Each receives the same absolute request deadline. At or after expiry the request returns a deadline error. The fixture checks before every stage and after the last one. A stage already running finishes its bounded batch. An expired request starts zero stages; expiry after the first or second batch leaves all later records untouched. The clock models ordering only. Production latency and selector thresholds are outside this measurement.
