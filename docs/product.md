# Product: launch scope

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
  - a check-run summary per PR, such as "would run 212 of 3,140 tests, 0 misses"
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
  - the API fails or times out
- **Done when:** design-partner repos show a median of at least 50% saved and fewer than 1 miss per 500 PRs.

## 4. Safety net
- **What it does:**
  - runs the full suite nightly (configurable) through the customer's CI
  - finds failures that selection skipped
  - searches commit history for the change that caused them
  - records the miss, alerts the team and retrains
- **Done when:** every miss is detected and attributed to a change within 24 hours.

## Next (Q2–Q3 2027)
- **Flaky test quarantine:** quarantined tests still run but can't block merges.
- **Merge gate:** a required check with path-based policies.
- **Verification budgets for agent-written changes,** plus an MCP server so agents can ask which tests to run.
- **More CI systems and languages:** GitLab CI, Buildkite, JVM.
