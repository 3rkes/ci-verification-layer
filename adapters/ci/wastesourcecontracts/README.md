# Reconciling two synthetic CI listings

Design review for issue #587. The question is whether two independently enumerated listings account for every expected job attempt in one fixed synthetic scope. A matching subtotal alone cannot answer it.

## Inputs

Before inspecting either listing, fix the immutable repository ID and the UTC interval `[from, until)`. Include a job when `from <= job_start < until`, even if its run began earlier. Parse timestamps with explicit offsets, convert to UTC, and preserve precision before comparing instants. An ambiguous or absent start leaves membership unknown.

Prepare three independent paper inputs for the same frozen case:

- The fixture author's receipt declares the scope and the exhaustive expected run, attempt and job roster, including each job's start. Write it from the scenario before constructing either listing. A receipt inferred from the listings cannot expose an omission common to both.
- Listing A enumerates runs, then attempts within each run, then jobs within each attempt. Preserve parent identities and the page trail for every enumeration, including empty child listings.
- Listing B enumerates job observations directly from a separately authored fixture. Its initial scope, pages and continuation trail are its own. Seeding B with A's run IDs, attempt list or final cursor would carry A's omissions into B.

For each path record the requested repository and window, the initial page for each enumeration, and each requested page's parent, page ID, successful traversal, returned identities and advertised successor or explicit end. Check the actual scope against the receipt. Follow each successor exactly once to a successful terminal page. A short page, a repeated cursor, a missing child traversal or a request without a response leaves coverage unknown. A terminal page proves only that its own listing ended.

Compare jobs by `(repository_id, run_id, attempt_number, job_id)` and normalized job start. Preserve distinct reruns, compare parent rosters wherever enumerated, and flag conflicting facts for the same key. The examples retain elapsed seconds solely to demonstrate the subtotal check. Status and conclusion are unnecessary for this comparison. Missing duration leaves the duration subtotal unknown without erasing an identified job.

## Hand review

From the repository root, open this design with `cat adapters/ci/wastesourcecontracts/README.md`. For each case, check the declared scope and page chains first. Then take each path's in-scope set difference against the receipt in both directions and compare the two paths' identities and facts. Only complete independent traversals with exact agreement establish coverage for this fixture. Keep individually corroborated observations when the scope result is unknown.

Both cases use synthetic repository `R7` and `[2026-01-01T00:00:00Z, 2026-01-31T00:00:00Z)`. The independent receipt lists run `80` and its two attempts. The following aliases expand to full job observations. Only `x` and `y` appear on the receipt.

| Alias | Repository | Run | Attempt | Job | Start (UTC) | Elapsed seconds |
|---|---|---|---|---|---|---:|
| x | R7 | 80 | 1 | 901 | 2026-01-01T00:00:00Z | 40 |
| y | R7 | 80 | 2 | 902 | 2026-01-02T00:00:00Z | 20 |
| z | R7 | 80 | 1 | 903 | 2026-01-01T00:01:00Z | 20 |

Each trail below independently requests repository `R7` and the exact interval above. Each named page denotes a requested, successfully traversed page. An arrow gives the successor advertised by the preceding page. `end` is an explicit terminal response marker. Parent labels identify separate enumerations, each starting at its first listed page.

**Agreement.** A's runs page `r1(80) → end` opens the run-80 attempts trail `a1(1) → a2(2) → end`. Its job trails are `j1(x) → end` under attempt 1 and `j2(y) → end` under attempt 2. B's independent trail is `b1(y) → b2(x) → end`. B supplies x's start as `2025-12-31T19:00:00-05:00`, exactly the included lower bound after normalization. Both trails close, both in-scope sets equal `{x,y}`, and all differences are empty. Result for this synthetic scope: one run, two attempts, two jobs and 60 observed seconds.

**Disputed attempt.** Keep the independent receipt and A's complete trail above. B now supplies `b1(x) → b2(z) → end`. B reaches its declared end and again reports two jobs totaling `40 + 20 = 60` seconds. Comparing full tuples reveals that B omitted run 80 attempt 2 and its job `y`, and supplied an extra job `z` under attempt 1. The receipt and A support `y`; B supplies no corroboration for it. Keep `x` and its 40 seconds as corroborated across both paths. Record both differences and leave overall coverage and the complete duration total **unknown**. Even if A repeated B's substitution, the independent receipt would still expose the missing attempt.

These hand calculations apply only to the synthetic records on this page. No executable test or live collection is part of this design.
