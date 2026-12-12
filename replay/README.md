# Replay recorded selections

Run `node replay/replay.js replay/fixtures/history.json` from the repository root.
The shadow CI job runs the same CLI on a two-PR synthetic history via the component test suite.
A successful comparison exits 0. A newly missed failed observation prints the complete report and exits 1. Invalid evidence exits 2 with a diagnostic and no metrics.

Supply the same local history format for another comparison. Each PR and run ID pair identifies one complete full run. The recorder supplies an independent inventory of canonical test IDs, a completeness flag, and every observation including retries. Normalize test errors to failed. Observation IDs must be unique within a run. Compare baseline and candidate decisions recorded for that same revision and inventory. Each test needs an explicit run or skip decision per side, including a reason for every skip. A full-suite decision expands to run for each inventory entry. This offline comparison consumes selector outputs and requires no service or credentials.

Skipped tests count once per run and side. Estimated minutes saved sum the observed test durations of all omitted executions, including retries. This estimates aggregate test time. Wall-clock savings and billed minutes require separate measurements. Each failed observation produces a separate miss with the provisional shadow fields test_id and flaky, plus PR, run and observation identity. A passing retry leaves earlier misses intact.
