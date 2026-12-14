# Fictional waste preflight denials

This test-only fixture models one in-memory preflight for issue #586. Its two fake hooks record a run read and a job read in a local array. Neither hook performs I/O. All inputs, costs and status strings are fictional and local to the test file.

The first applicable row determines the returned status.

| Condition | Status | Hook calls |
| --- | --- | --- |
| The caller omits `mode` or supplies anything except `synthetic-read` | `missing_explicit_mode` | None |
| `allowance` is invalid or cannot cover both reads together | `insufficient_evidence_budget` | None |
| `retention` is absent or differs from `known` | `unknown_retention` | None |
| All checks pass | `ready` | `readRuns`, then `readJobs`, once each |

The run read costs two fictional evidence units and the job read costs one. An allowance must be a JavaScript safe integer from zero through four, inclusive. Two units cover the first read alone but trigger neither hook. Three units cover both exactly.

From the repository root with Node.js 22 and npm, run `cd adapters/ci/wastepreflightdenials && npm test`. No install step is required. The expected result is seven passing named tests with zero skips.
