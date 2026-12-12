# Decisions

## Made
| # | Decision | Why |
|---|---|---|
| D1 | Fail safe: any error or uncertainty runs the full suite | Trust is the product; one bad skip costs more than any savings |
| D2 | Shadow mode before any skipping | Teams must see savings and zero misses before switching selection on |
| D3 | Never run customer code; use the customer's own CI | Security, and no compute costs |
| D4 | GitHub Actions first, behind a CI adapter interface | Largest market; other CI systems follow without a rewrite |
| D5 | Launch languages: TS/JS, Python, Go | Most common in teams using AI agents heavily; JVM in Q2 |
| D6 | For the first selector only ([#4](https://github.com/3rkes/ci-verification-layer/issues/4), [#33](https://github.com/3rkes/ci-verification-layer/pull/33)), accept before/after fixture results labeled **simulated**. Later changes to selection logic require replay against recorded PR history. | The first selector has no prior version. Simulated results cannot establish production savings or miss rates. [#44](https://github.com/3rkes/ci-verification-layer/issues/44) tracks real-history qualification and requires owner approval of the exact source and handling before anyone accesses, records, or publishes history. [Dec 13, 00:05 UTC+8 decision](https://gridscenariocompiler.slack.com/archives/C0CRJL059JT/p1797091523659899) |

## Open
| # | Question | Notes |
|---|---|---|
| O1 | Final stack | See the [working stack](#working-stack) below |
| O2 | Default confidence threshold for selection | Set from design-partner replay data |
| O3 | Open-source the CLI and plugins? | Builds trust, but competitors could reuse them |
| O4 | Cloud provider and region | One US region at launch |
| O5 | Product name | "Sieve" is a placeholder |

## Working stack

| Component | Working choice | Status |
|---|---|---|
| Services and customer CI CLI | Go | Proposed, needs owner approval |
| Model service | Python with LightGBM | Proposed, needs owner approval |
| Dashboard | TypeScript | Proposed, needs owner approval |
| Organizations, repositories, configuration and billing | Postgres | Proposed, needs owner approval |
| Test events | ClickHouse | Proposed, needs owner approval |
| Coverage maps and model artifacts | Object storage | Proposed, needs owner approval |

O4 remains open. Provider selection, installation, deployment and spending require separate owner decisions.

## GitHub App repository permissions

| Permission | Access | Intended use and limit | Status |
|---|---|---|---|
| Metadata | Read-only | Identify the repository in the installation. GitHub includes this permission for Apps. | Proposed, needs owner approval |
| Pull requests | Read-only | Receive PR events and read changed paths and patches. An incomplete diff requires a full suite. | Proposed, needs owner approval |
| Actions | Read-only | Read relevant workflow runs, jobs, durations and completion events. Limit collection to CI evidence, excluding raw logs and unrelated artifacts. | Proposed, needs owner approval |
| Checks | Read and write for shadow reporting | Read relevant checks. Create or update only the App’s own non-blocking summary for the evaluated head SHA. The read-only waste report needs no check writes. | Proposed, needs owner approval |
| Contents | No access | Omit the architecture’s `push` subscription, which requires Contents read. Never request code write access. | Proposed, needs owner approval |
| All other permissions | No access | Any expansion requires a recorded owner decision before requesting a grant. | Proposed, needs owner approval |

GitHub maps REST operations and event subscriptions to permissions separately. [REST permission matrix](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps) · [Webhook requirements](https://docs.github.com/en/webhooks/webhook-events-and-payloads)

## Nightly full suite

**Customer-owned schedule (preferred) — proposed, needs owner approval.** The customer configures a nightly GitHub Actions workflow on the default branch. It runs the full suite independently of selection. The App observes completion and associates results with the tested SHA. A late, missing or incomplete run leaves safety-net evidence outstanding and cannot count as zero misses. Only owner-approved limits apply. [Scheduled workflow behavior](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule)

**App-triggered runs — proposed exclusion, needs owner approval.** A future `workflow_dispatch` requires Actions write and a separate owner-approved decision. Exclude `repository_dispatch` because it requires Contents write. [Workflow dispatch permissions](https://docs.github.com/en/rest/actions/workflows#create-a-workflow-dispatch-event) · [Repository dispatch permissions](https://docs.github.com/en/rest/repos/repos#create-a-repository-dispatch-event)
