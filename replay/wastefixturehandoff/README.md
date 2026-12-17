# Synthetic waste fixture handoff

From the repository root, run `node --test replay/wastefixturehandoff/handoff.test.js`.
To inspect one replay, run `node replay/replay.js replay/wastefixturehandoff/alpha-input.json` (or use beta-input.json).

Each view pairs a synthetic full run with a handwritten expected replay report. The manifest pins the exact input and output bytes separately with SHA-256. Both views have a 30,000 ms synthetic baseline subtotal. Their PRs, tests and missed observations have different identities. Each passing retry preserves the preceding failed observation.

The artifacts establish reproducibility for those two examples. Provider inventory, cohort coverage, elapsed report generation time, billed usage and realized savings are unverified.
