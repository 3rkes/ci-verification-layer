# CLAUDE.md

## What this is
The CI verification layer: a GitHub App plus a CI step that picks which tests to run for each code change, proves it would have missed nothing (shadow mode), and catches misses with periodic full runs. The main users are engineering teams whose code is increasingly written by AI agents.

**Deadline:** public launch in January 2027.

## Rules that must never be broken
1. **Fail safe.** On any error, timeout (3 seconds) or low confidence, the CI step runs the full suite. Our outage must never block or weaken a customer's CI.
2. **Never execute customer code.** Tests always run in the customer's own CI.
3. **Minimal access.** We need diffs, file paths, test results and coverage. We never need write access to code. Don't add permissions without a recorded decision.
4. **Honest miss accounting.** A miss is any real failure that selection skipped. Never hide, round away or exclude misses. The miss rate is the product's trust.
5. **No lock-in to one CI system.** GitHub Actions comes first, but keep CI-specific code behind an adapter interface so GitLab, Buildkite and CircleCI can follow.
6. **Every skip is explainable.** For each test we skip, store why: which rule or model score.

## Scope for launch
- **In:**
  - waste report
  - shadow mode
  - selection
  - safety net
  - GitHub Actions
  - TypeScript/JavaScript (Jest, Vitest), Python (pytest), Go (go test)
- **Out:**
  - test generation
  - our own CI runners
  - self-hosted deployment
  - other CI systems and languages (Q2 2027 and later)

## Business facts that affect engineering
- **Pricing is a share of the CI minutes saved.** Savings must be measured accurately per repo and kept auditable, because invoices depend on it.
- **Launch success is measured by:** the share of shadow-mode teams that switch selection on and pay (target: at least 20% by March 31, 2027).

## Working conventions
- Record significant decisions in `docs/decisions.md`: technology, permissions, data stored, and selection safety rules.
- Changes to selection logic need a replay test against recorded real PR history. Report savings and misses before and after.
- Keep the CLI small, fast and dependency-light. It runs in every customer CI job.
