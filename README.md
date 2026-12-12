# CI verification layer

Decides which tests need to run on each code change, especially changes written by AI agents. It cuts CI time and cost without letting bugs through.

## The core loop
1. **Waste report:** read a repo's CI history (read-only) and show how many minutes went to tests that couldn't have failed.
2. **Shadow mode:** for each pull request, record which tests we *would* run, compare with the full run, and count misses. Nothing is skipped.
3. **Selection:** the CI step asks our API which tests to run for a diff, and runs only those.
4. **Safety net:** periodic full runs catch any miss. We find the change that caused it and tighten the model.

Later: flaky test quarantine, a merge gate, and verification budgets for agent-written changes.

## Docs
- [CLAUDE.md](CLAUDE.md): rules and context for anyone (human or AI) working here
- [docs/product.md](docs/product.md): what we're building first, and when each part is done
- [docs/architecture.md](docs/architecture.md): components, data flow, technology choices
- [docs/decisions.md](docs/decisions.md): decisions made and decisions still open

## Targets
| Metric | Target |
|---|---|
| Misses (failures selection would have skipped) | below 1 in 500 PRs |
| Median test minutes saved | at least 50% |
| Selection API latency, p95 | under 1 second |
