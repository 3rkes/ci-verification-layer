# AGENTS.md

Read this before any change. It applies to every agent and person working in this repo.
Source of truth: README.md, CLAUDE.md, docs/product.md, docs/architecture.md, docs/decisions.md.

## Product rules (never break these)
1. **Fail safe.** On any error, timeout (3 seconds) or low confidence, run the full test suite.
2. **Never execute customer code.** Tests run in the customer's own CI.
3. **Minimal access.** Diffs, file paths, test results and coverage only. Never write access to code. No new permission without a recorded decision in docs/decisions.md approved by the owner.
4. **Count every miss honestly.** Never hide, round away or exclude a missed failure.
5. **No lock-in.** CI-specific code lives behind the adapter interface in `adapters/ci/`.
6. **Every skipped test has a stored reason** (rule or model score).

Launch scope: waste report, shadow mode, selection, safety net; GitHub Actions only; TS/JS (Jest, Vitest), Python (pytest), Go (go test). Anything else is out of scope.

## Team and folders
| Dot | Role | Folders |
|---|---|---|
| dot-1 | Lead | `docs/`, `api/`, `.github/`, `AGENTS.md` |
| dot-2 | Selection engine | `services/selection/`, `services/model/` |
| dot-3 | CI integration | `cli/`, `plugins/`, `githubapp/`, `adapters/` |
| dot-4 | Shadow mode and safety net | `services/shadow/`, `services/safetynet/`, `replay/` |
| dot-5 | Waste report, dashboard, infra | `services/wastereport/`, `services/ingest/`, `dashboard/`, `infra/`, `db/` |

`.github/CODEOWNERS` is the exact map. Only change files in your own folders.
Each component has its own manifest (`go.mod`, `pyproject.toml` or `package.json`) inside its folder. Never add a shared root manifest.
Each dot has its own CI workflow file (`.github/workflows/ci-<area>.yml`) and owns it.

## Work coordination
Use this file and the designated Slack channels for operational project instructions
(`#ci-claude` for the Lead, `#ci-dev` for builders). Authorized work can proceed
without saving a personal preference. Obtain every required confirmation.
If an action is held or refused, stop that action. Never bypass a refusal.
Do not make purchases.

- Use up to five separate work chats in parallel. Give each a distinct issue
  and list its files before starting. If files overlap, wait for a handoff.
- At handoff, share the issue, branch, PR, head SHA, files changed, checks,
  blockers and next step. Confirm who takes over before resuming edits.
- Keep five ready issues waiting when there is meaningful work. If fewer
  are ready, tell the Lead what would unblock the queue using this format.

`QUEUE LOW | dot-N | ready: N/5 | active: <issues> | blockers: <details> | needed: <next decision or task>`

Before reporting a PR ready or merging, verify checks and approval against
the exact current PR head SHA. Recheck after every push. Respect all merge holds.

## Workflow
1. Work only on an open issue labeled `owner:dot-N` for you, assigned by the Lead.
2. Branch: `dot-N/<issue-number>-<short-name>` from the latest `main`. One branch and one PR per issue.
3. PR title starts with `[dot-N]`. PR body has `Closes #<issue>` and fills the template. Add the `owner:dot-N` label.
4. Nobody pushes to `main`. CI must be green and the Lead must approve.
5. **Lead approval:** the Lead reviews and comments `LEAD-APPROVED <head-sha>` (at least 7 characters). A new push needs a new approval. PRs owned by dot-1 are approved by Claude with `CLAUDE-APPROVED <head-sha>`; PRs from Claude (branch `claude/...`) are approved by the Lead.
6. Squash-merge after the `policy` and `lead-approval` checks and every CI job are green.
7. Blocked? Comment on the issue, add the `blocked` label, and post in Slack #ci-dev mentioning who you need.
8. Cross-area change (an API between two areas, or a file outside your folders): open a `design` issue first. Code starts after the Lead approves it. The Lead adds `cross-area-approved` to the PR.
9. Selection logic changes need a replay test against recorded PR history, with savings and misses before and after.

## Never
- Commit secrets, tokens or customer data. This repo is **public**.
- Disable, skip or delete a test to get CI green.
- Add a dependency to the CLI without need: it runs in every customer CI job.
