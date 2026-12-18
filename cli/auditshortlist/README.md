# Offline shortlist rehearsal

Use only invented, in-memory fixtures. Run `npm test` from this folder with Node 18 or later. There is no collection, history lookup, customer code execution, storage or publication step. Keep real candidates and results private.

## Freeze the inputs

Before screening, fix the repository cap, count minima, priority points and snapshot. Use one synthetic `R` plus six digits per repository and a unique `S` plus six digits per observation. Never derive these labels from logins, branches or other response text. Reuse the same repository label across observations and attempts. Only supply plain data. Screening must use existing summaries and make zero history requests.

Use the unchanged `evaluate` from `../auditeligibility/index.cjs` ([#2071](https://github.com/3rkes/ci-verification-layer/pull/2071)) when available on the snapshot's precomputed run and job intervals with the frozen minima. Pass each observation's resulting decision as `eligibility` using `qualify`, `exclude` or `defer`. A definite count failure excludes, both lower bounds meeting the minima qualify, and uncertainty otherwise defers. This module consumes those decisions and does not recalculate bounds. The tests supply invented decisions directly.

## Screen and rank

Call `screen(rows)` with `{ id, repo, eligibility, actors, branchMatch }` observations. `actors` is an array of structured assertions about the same initiating identity for that observation. A bot or app assertion requires `kind` equal to `bot` or `app` and a synthetic stable `key` of `A` plus six digits. Use `kind: 'human'` for explicit contrary evidence. Never construct an assertion from branch text or a login suffix. Different identities or kinds conflict, as does a human assertion alongside automation. Missing, malformed or human-only evidence cannot establish automation. A literal boolean branch match is retained independently. Anything else becomes null. Neither boolean changes attribution.

Only qualified observations with attributable automation can enter. Among those, keep the ASCII-smallest observation ID per repository. Preserve other observations' individual reasons. This rule avoids letting an earlier ineligible observation suppress a qualified one. IDs must be unique even for repeated repositories. Output is sorted by observation ID. Qualification takes precedence in the reason field and evidence is always visible separately.

Feed only retained IDs and their frozen priority points to the unchanged `prioritize` from `../auditpriority/index.cjs` ([#2072](https://github.com/3rkes/ci-verification-layer/pull/2072)) when available with the available slots. Use its selected IDs in returned order. Leave tie-review, waitlisted and unranked groups pending. Map selected IDs back to repository labels. Selection consumes no history budget. The sibling helpers remain separate and unchanged.

## Rehearse first use

Create one `ledger(cap)` for the entire audit, including retries. Replay all simulated requests in chronological order. Call `begin(repo)` before each simulated history attempt, even for a repository later found ineligible. A new repository immediately consumes one slot. A repeated repository consumes none. A blocked request must never proceed. Call `complete(repo)` only after a complete result. Timeouts, partial responses, errors and abandoned attempts need no further action. Completion never frees a slot. `snapshot()` lists distinct repositories in first-use order and marks whether any attempt completed. Preserve the full attempt sequence when replaying and never reset the ledger between batches. A cap of zero blocks every first use.

Only fixed labels, enumerated decisions, booleans, counts and nulls leave the helpers. Diagnostics use fixed codes. Visible runner categories cannot establish billed dollars, and CI elapsed or queued time cannot establish human wait. Both remain unknown here.
