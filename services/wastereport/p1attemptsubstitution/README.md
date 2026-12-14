# P1 worksheet: November equal-duration attempt substitution

Manual offline control for #760. All identifiers and observations below are invented. A proof for either native artifact requires a successful capture-to-accounting comparison for the same invocation. Report bytes alone cannot establish membership.

## Freeze the capture before inspecting accounting

The request names repository `fixture/ochre` and UTC window [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z). Traversal is partial. All four executions started inside this window. None has pricing evidence. The window, durations and coverage follow the [November fixture](../exactdurationrender/fixtures/november.json). In the table, each key is ordered (repo, run, attempt, job). Copy all four keys onto paper as the expected membership, one occurrence each.

| Captured key | Elapsed milliseconds | Verified attribution |
| --- | ---: | --- |
| (fixture/ochre, 811, 2, 971) | 2000 | retry |
| (fixture/ochre, 811, 1, 971) | 61000 | first |
| (fixture/ochre, 811, 1, 973) | untimed | first |
| (fixture/ochre, 811, 1, 974) | untimed | first |

The capture gives 4 observed jobs, 2/4 timed, 0/4 priced and (2000 + 61000)/1000 = 63 observed seconds. Only the first job contributes to the verified retry subtotal of 2 seconds. Partial traversal leaves full count and duration unknown. Billing is unknown.

## Reproduce the three comparisons by hand

For each case, take a fresh copy of the capture table for the accounting candidate, keeping the exact invocation scope and traversal above. Use these edits independently.

| Case | Capture evidence | Accounting edit | Expected missing key | Expected extra key |
| --- | --- | --- | --- | --- |
| Clean | As printed | Reverse row order | none | none |
| Substitution | As printed | Replace attempt 2 by 3 on the 2000 ms retry row only | (fixture/ochre, 811, 2, 971) | (fixture/ochre, 811, 3, 971) |
| Unknown | Mark attribution for the 2000 ms row unknown in this case's capture | Make the same attribution unknown in accounting | none | none |

1. Cross off each accounting key against one identical frozen key. Record unmatched keys on each side, then compare with the table. On matched rows compare duration, pricing and attribution to the case's capture.
2. For substitution, both attempts are retries. Even retry subtotal, elapsed time and row count agree. Each proof must still fail on the missing and extra keys before any native output. Try using the clean report as the proposed output in each mode: its matching totals cannot rescue either proof.
3. For unknown, membership and measurements still agree. Only 61000 ms has verified first-attempt attribution. The other 2000 ms lacks verified attribution, so the observed retry value is unknown. Keep the 63 observed seconds.
4. Score text and JSON separately against the records below. Compare each to the capture-derived expectations above. Reject raw run, attempt or job identities in either output. The labels here belong only to this worksheet.

| Case | Text proof | JSON proof |
| --- | --- | --- |
| Clean | Accept common record plus `Observed retry: 2 s` | Accept common fields plus `"retry_ms":2000` |
| Substitution | Reject; no text report | Reject; no JSON report |
| Unknown | Accept common record plus `Observed retry: unknown` | Accept common fields plus explicit `"retry_ms":null` |

Common text record:

```text
Repository: fixture/ochre
Window UTC: [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)
Traversal: partial
Observed jobs: 4
Timed: 2/4
Priced: 0/4
Observed duration: 63 s
Full jobs: unknown
Full duration: unknown
Billing: unknown
```

Common JSON fields (add the case's retry member to this object):

```json
{"repo":"fixture/ochre","start_inclusive":"2026-11-01T00:00:00Z","end_exclusive":"2026-12-01T00:00:00Z","traversal":"partial","jobs":4,"timed":2,"priced":0,"observed_ms":63000,"full_jobs":null,"full_ms":null,"billing":null}
```

For a format-specific cross-check on unknown, replace just the text retry line with `Observed retry: 0 s`. Text fails while the original JSON passes. Restore text and delete just the JSON retry member. Text passes while JSON fails. The worksheet establishes synthetic acceptance expectations only.
