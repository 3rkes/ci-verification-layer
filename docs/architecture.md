# Architecture

```
GitHub App ──webhooks (pull_request, workflow_run)──▶ Ingest API ──▶ Queue ──▶ Test event store
CI step (CLI) ──diff + SHA──▶ Selection API ◀── Model service ◀── coverage maps + history
Test-runner plugins ──JUnit results + per-test coverage──▶ Ingest API
Customer-scheduled nightly full suite ──observed results + tested SHA──▶ miss detection ──▶ retrain + alert
Dashboard ◀── Postgres (orgs, repos, config, billing)
```

## Components
| Component | Responsibility |
|---|---|
| **GitHub App** | Read repository metadata, PR paths and patches, relevant Actions run/job evidence and checks. For shadow reporting, write only the App’s own non-blocking summary for the evaluated head SHA. Waste reports are read-only. Contents and all other permissions have no access. See [D8 repository permissions](decisions.md#github-app-repository-permissions) for collection limits. |
| **CLI / GitHub Action** | Send the diff, receive the test list, output it in the runner's syntax. Run the full suite on any error, a 3-second timeout, an incomplete diff or low confidence. |
| **Test-runner plugins** | pytest plugin, Jest/Vitest reporter, `go test` wrapper. Send per-test results; send per-test coverage on full runs. |
| **Selection engine** | Three layers: (1) coverage map plus import graph, (2) a per-repo learned model scoring each test's chance of failing, (3) safety rules that force tests or a full run. Returns the selected tests and the reason for each skip. Stores the rule or model score for each skip. |
| **Safety net** | The customer schedules and executes the [nightly full suite](decisions.md#nightly-full-suite) on the default branch independently of selection. Observe completion, match results to the tested SHA, attribute every missed failure, alert the team and feed results back into training. Late, missing or incomplete runs leave evidence outstanding. |
| **Dashboard** | Waste report, shadow results, savings, miss rate, settings, billing. |

CI-specific integrations stay behind the adapter interface in `adapters/ci/`. All customer code executes in the customer’s CI.

Under [D6 and D9](decisions.md), the first selector’s simulated before/after replay is for code review only. Shadow use, reporting selection savings and later selection logic changes require replay against real recorded PR history. Synthetic evidence cannot establish readiness or a measured miss rate.

## Learned model features
- History of a test failing when a given file changes
- How recently the test failed
- Change size and the number of files touched
- Whether the author is a human or an agent
- Time since the last full run

## Data
- **Postgres:** orgs, repos, configuration, billing.
- **ClickHouse:** test events. Expect billions of rows.
- **Object storage:** coverage maps, model artifacts.

## Working stack

[D7](decisions.md#working-stack) records the approved choices for services and storage. Provider, region, provisioning and spend remain open under O4.
- Go for the CLI and backend services
- Python (LightGBM) for the model service
- TypeScript for the dashboard

## Must-have metrics
- Minutes saved per repo
- Miss rate
- Selection latency (p50, p95)
- Share of PRs that fell back to a full run
