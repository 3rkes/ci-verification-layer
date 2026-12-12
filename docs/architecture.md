# Architecture

```
GitHub App ──webhooks (PR, push, workflow_run)──▶ Ingest API ──▶ Queue ──▶ Test event store
CI step (CLI) ──diff + SHA──▶ Selection API ◀── Model service ◀── coverage maps + history
Test-runner plugins ──JUnit results + per-test coverage──▶ Ingest API
Safety-net scheduler ──triggers full runs in customer CI──▶ miss detection ──▶ retrain + alert
Dashboard ◀── Postgres (orgs, repos, config, billing)
```

## Components
| Component | Responsibility |
|---|---|
| **GitHub App** | Read metadata, PRs, checks and Actions history; write check runs. No code write access. |
| **CLI / GitHub Action** | Send the diff, receive the test list, output it in the runner's syntax. Run the full suite if the API takes more than 3 seconds or fails. |
| **Test-runner plugins** | pytest plugin, Jest/Vitest reporter, `go test` wrapper. Send per-test results; send per-test coverage on full runs. |
| **Selection engine** | Three layers: (1) coverage map plus import graph, (2) a per-repo learned model scoring each test's chance of failing, (3) safety rules that force tests or a full run. Returns the selected tests plus the reason for each skip. |
| **Safety-net scheduler** | Trigger full runs, detect misses, find the change that caused each one, feed results back into training. |
| **Dashboard** | Waste report, shadow results, savings, miss rate, settings, billing. |

## Learned model features
- History of a test failing when a given file changes
- How recently the test failed
- Change size and the number of files touched
- Whether the author is a human or an agent
- Time since the last full run

## Data
- **Postgres:** orgs, repos, configuration, billing.
- **Columnar store (ClickHouse proposed):** test events. Expect billions of rows.
- **Object storage:** coverage maps, model artifacts.

## Proposed stack (not final; see decisions.md)
- Go for the CLI and backend services
- Python (LightGBM) for the model service
- TypeScript for the dashboard

## Must-have metrics
- Minutes saved per repo
- Miss rate
- Selection latency (p50, p95)
- Share of PRs that fell back to a full run
