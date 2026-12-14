# Attempt membership for an observed retry

This paper control for [#682](https://github.com/3rkes/ci-verification-layer/issues/682) uses fictional repository `fixture/alpha` and the half-open UTC interval `[2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)`. Job start determines inclusion. Both fictional listings independently identify run `10`, created October 12, and run `11`, created November 3. Searching only for parents created in November would lose job `102`, which starts exactly at the lower bound.

## Fixed source rows

All times below are UTC in 2026. Each attempt-specific listing supplies its repository, run and attempt through its listing scope. Each row below belongs to `fixture/alpha`.

| Row | Run | Attempt | Job | Start | End |
|---|---:|---:|---:|---|---|
| A1 | 10 | 1 | 101 | Oct 12 09:00:00 | Oct 12 09:00:05 |
| A2 | 10 | 2 | 102 | Nov 01 00:00:00 | Nov 01 00:00:02 |
| A3 | 11 | 1 | 201 | Nov 03 12:00:00 | Nov 03 12:00:08 |

The independent run-wide listing (`filter=all`) supplies these rows for `fixture/alpha`. Its source contains no attempt field.

| Row | Run | Job | Start | End |
|---|---:|---:|---|---|
| W1 | 11 | 201 | Nov 03 12:00:00 | Nov 03 12:00:08 |
| W2 | 10 | 102 | Nov 01 00:00:00 | Nov 01 00:00:02 |
| W3 | 10 | 101 | Oct 12 09:00:00 | Oct 12 09:00:05 |

## Hand reconciliation

Match repository, run and job before filtering by time. W1 matches A3 alone, W2 matches A2 alone and W3 matches A1 alone. Each pair agrees on both timestamps. Count each execution once across listings. W3 corroborates the older first attempt and contributes no November seconds. W1 contributes eight first-attempt seconds. W2 contributes two seconds whose retry attribution comes from A2's attempt-specific scope. Reading W2 back still gives run `10`, job `102` and two timestamps. Only A2 supplies attempt `2`.

**Fixed positive expectation:** two observed and timed in-window jobs, ten observed seconds, one observed retry, two observed retry seconds. Whole-window coverage and whole-window retry seconds remain unknown. Agreement on these rows cannot establish retention, exhaustive older-parent discovery or complete pagination.

## Same-subtotal negative controls

Start each case from the original tables. Apply only the stated edit to the attempt-specific evidence. W1–W3 always remain exactly as printed, so their timed November subtotal stays ten seconds.

| Case | Exact change | Expected readback for W2 |
|---|---|---|
| Missing | Remove A2. | No membership for `fixture/alpha / 10 / 102`. |
| Ambiguous | Keep A2 and add a copy under run `10`, attempt `1`, with the same job and times. | Two candidate attempts, `1` and `2`. |
| Conflicting | Keep A2 and add a copy under the same attempt, changing only its end to `Nov 01 00:00:03`. | The same execution has incompatible end times. Choosing the copy that agrees with W2 would hide the conflict. |
| Foreign | Move A2 to repository `fixture/beta`, keeping every other value. | The sole apparent match belongs to a different repository. |

**Fixed negative expectation for each case:** the run-wide source still shows two timed in-window jobs and ten observed seconds. W1 retains its first-attempt witness. W2 lacks a unique, consistent in-scope witness, so the observed retry count and retry seconds are both unknown. Reporting zero would classify W2 without evidence. The whole-window result remains unknown. In the conflicting-time case, ten seconds describes the run-wide observation only; it is not a reconciled duration claim.

## Exact offline review

From a checkout containing this document, run `cat adapters/ci/p1attemptwitness/README.md`. Cover the expectation paragraphs. Starting with W1, W2 and W3 in printed order, write down every matching A row and check both endpoints. Strike rows starting outside the interval, then tally observed jobs, elapsed seconds and uniquely attributed retries. Compare with the fixed positive expectation. Restore the original A rows before applying each negative edit, repeat the tally, and compare with the fixed negative expectation. Finish by reading W2 directly from its source table in all five cases and checking that its attempt remains absent.

For project context, read the older-parent, independent recount and job `102` examples in the [acquisition design at the reviewed pin](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/adapters/ci/wasteacquisitiondesign/README.md) and the scope and nullable retry requirements in [#655](https://github.com/3rkes/ci-verification-layer/issues/655). The tables here are review fixtures only.
