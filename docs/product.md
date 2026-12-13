# Product: launch scope

Launch supports GitHub Actions with Jest and Vitest (TypeScript/JavaScript), pytest (Python), and go test (Go). All tests run in the customer’s CI. See the [decision log](decisions.md) for D6–D9.

## 1. Waste report
- **What it does:** the user connects a GitHub repo read-only. We analyze at least 30 days of Actions history and show:
  - total CI minutes and cost
  - minutes spent on changes that touched code unrelated to the tests run
  - the share of changes written by agents
  - flaky tests and the time they wasted
  - estimated savings
- **Done when:** a correct report is ready in under 15 minutes, with no CI changes required.

## 2. Shadow mode
- **What it does:** for each PR, compute the selected test set, let the full suite run as normal, and compare the two.
- **Output:**
  - the App’s own non-blocking check-run summary for the evaluated PR head SHA, such as "would run 212 of 3,140 tests, 0 misses"
  - after 14 days, a repo summary: minutes that would have been saved, misses, confidence
- **Done when:** misses are counted correctly against real full runs.

## 3. Selection
- **What it does:** the CI step sends the diff and gets back a test list in the runner's own syntax.
- **Always run:**
  - tests that cover changed files
  - recently failed tests
  - tests the user marked "always run"
- **Run the full suite when:**
  - build config, lockfiles or CI files change
  - the change touches unknown or new code with no coverage data
  - confidence is below the threshold
  - the diff is incomplete, any error occurs, or the API reaches the 3-second timeout
- Store the rule or model score for every skipped test.
- Under D6 and D9, simulated before/after fixtures are for code review of the first selector only. Replay against real recorded PR history is required before shadow use, reporting any selection savings, or later selection logic changes. Synthetic results cannot establish readiness, measured savings or miss rates.
- **Done when:** design-partner repos show a median of at least 50% saved and fewer than 1 miss per 500 PRs.

## 4. Safety net
- **What it does:**
  - the customer configures the nightly full-suite schedule on the default branch and runs it independently of selection in GitHub Actions
  - the App observes completion and associates results with the tested SHA. Late, missing or incomplete runs leave evidence outstanding and cannot count as zero misses
  - finds failures that selection skipped
  - searches commit history for the change that caused them
  - records every real failure selection skipped without rounding or exclusions, alerts the team and retrains
- **Done when:** every miss is detected and attributed to a change within 24 hours.

## Next (Q2–Q3 2027)
- **Flaky test quarantine:** quarantined tests still run but can't block merges.
- **Merge gate:** a required check with path-based policies.
- **Verification budgets for agent-written changes,** plus an MCP server so agents can ask which tests to run.
- **More CI systems and languages:** GitLab CI, Buildkite, JVM.
