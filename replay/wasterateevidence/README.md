# Synthetic runner-rate evidence

This offline audit uses repository-owned job observations and invented model units per runner-minute. The expected numbers in `audit.test.js` are hand-calculated independently of `audit.js`. A null history means inventory unavailable. An empty array means a complete inventory observed with zero jobs. Null minutes mean an untimed job.

| Named case (prefix `synthetic runner rates / `) | Measured minute subtotal | Estimated unit subtotal | Estimated whole history |
|---|---:|---:|---:|
| complete priced | 2 + 4 = 6 | 2×3 + 4×5 = 26 | 26 |
| unpriced | 2 + 4 = 6 | unknown | unknown |
| mixed priced and unpriced | 2 + 4 = 6 | 2×3 = 6 | unknown |
| conflicting revisions | 2 + 4 = 6 | 2×3 = 6 | unknown |
| conflicting revisions with equal units | 4 | unknown | unknown |
| conflicting values in one revision | 4 | unknown | unknown |
| identical rate copies | 2 + 4 = 6 | 2×3 + 4×5 = 26 | 26 |
| measured empty | 0 | 0 | 0 |
| missing history | unknown | unknown | unknown |
| missing duration | unknown | unknown | unknown |
| partially timed | 2 | 2×3 = 6 | unknown |

B's conflicting revisions supply 5 and 7 invented units per minute. Even agreement on 5 units cannot identify a unique revision. Contradictory values within one revision also leave B unresolved. Identical evidence counts once. Every case checks both rate orders. Empty sums require observed emptiness. A partial subtotal covers only supported jobs. Actual billing stays unknown in every row.

From the repository root, run the named cases with `node --test replay/wasterateevidence/audit.test.js`. Run normal replay discovery with `npm_config_offline=true npm_config_audit=false .github/scripts/run-area-tests.sh replay`. The hosted shadow workflow invokes the same script with `services/shadow services/safetynet replay`. Its Node test output identifies each case by the names above.

The fixture assumes a single complete job inventory when present, small whole numbers, and exact synthetic runner identifiers. It exercises no production collector, invoice, billing policy, discounts, or real rate schedule. Recorded-history evidence required by #44 remains separate.
