# Safe exit after incomplete collection

Issue #602 proposes a caller contract for an offline waste-report collector. The caller can inspect independently validated observations after collection stops. Only a complete collection can supply the requested total. This design describes synthetic evidence at `f44fe7f0b62ce4d9a620a1bc873d52c2c993f7bf`.

## Caller contract

For the requested measure, return `state=complete` and exit `0` only when all required evidence is verified. On any failure below, return `state=incomplete`, the reason shown, and exit `1`. Return `total=null` and `timing=null` on every incomplete exit. `retained` contains only validated observations, and `retainedCount` is its length. A retained count of zero says how much evidence the caller has. It cannot certify an empty collection. Even on success, a count-only fixture leaves `timing=null`.

| Collection failure | Caller reason | Evidence available on exit `1` | Named synthetic test |
|---|---|---|---|
| Budget depleted before capture | `budget_depleted` | Capture unobserved. Retain 0 observations and schedule no retry. | [Budget fixture](../wasteanonymousbudget/preflight.test.js), `depleted budget keeps capture unobserved and retry unscheduled` |
| Request cap reached before the final jobs path | `request_cap` | After 6 reads retain the 1 verified in-window job, `at-lower`. The final path remains unread. | [Window fixture](../wastetimecutoff/cutoff.test.mjs), `request cap before the final jobs path preserves partial evidence` |
| Later terminal body truncated | `invalid_terminal_body` | Retain the 2 validated first-attempt rows. Discard the damaged body even though its jobs array appears closed and the next link is absent. | [Terminal fixture](../wastepageevidence/terminal.test.cjs), `later terminal body ends early after the jobs array` |
| Required attempt missing from returned pages | `missing_attempt` | The independent roster lists 2 attempts. Retain the 2 rows from attempt 1. Attempt 2 has no observed page. | [Terminal fixture](../wastepageevidence/terminal.test.cjs), `clean terminal missing a roster attempt leaves retry total unknown` |
| Job start missing despite matching roster | `missing_start` | All 7 paths were read. Retain 0 verified in-window jobs. The undated job's window membership is unresolved. | [Window fixture](../wastetimecutoff/cutoff.test.mjs), `matching roster with a missing start cannot certify an empty window` |

## Worked comparison

Request the retry-row count for the synthetic roster `{1, 2}`. Attempt 1 has `build` and `lint`. Attempt 2 declares zero jobs. Both pages have no next link.

- **Positive.** With both bodies intact, 2 of 2 attempts validate. The terminal fixture's `clean terminal with identical known rows and independent roster verifies zero` expects `status=complete` and `retryRows=0`. The proposed caller result is `{"state":"complete","reason":null,"retained":[[1,"build"],[1,"lint"]],"retainedCount":2,"total":0,"timing":null,"exit":0}`.
- **Failure.** Remove only the final closing brace of attempt 2's body. Now 1 of 2 attempts validates. The truncation test above expects `status=partial` and `retryRows=null`. The proposed caller result is `{"state":"incomplete","reason":"invalid_terminal_body","retained":[[1,"build"],[1,"lint"]],"retainedCount":2,"total":null,"timing":null,"exit":1}`.

## Offline review

From the repository root, inspect the exact assertions with `git grep -n -A 8 -F -e 'depleted budget keeps' -e 'request cap before' -e 'later terminal body ends early' -e 'clean terminal missing a roster attempt' -e 'matching roster with a missing start' -e 'clean terminal with identical known rows' f44fe7f0b62ce4d9a620a1bc873d52c2c993f7bf -- adapters/ci/wasteanonymousbudget/preflight.test.js adapters/ci/wastetimecutoff/cutoff.test.mjs adapters/ci/wastepageevidence/terminal.test.cjs`. Follow `checkDamage` in the terminal fixture for the shared negative assertions.

The three fixtures exercise separate budget, traversal, and terminal-body decisions. Their assertions support the evidence counts above. The common caller fields, reason strings, and process exits are design decisions. A production CLI implementing them has not been demonstrated. The examples are hand-worked.
