# Shadow rollout gates — offline design review

[Issue #641](https://github.com/3rkes/ci-verification-layer/issues/641) · Design only · All examples synthetic

**Current decision for this exercise: no activation.** The examples below
test how a reviewer would decide whether evidence qualifies. Neither supplies
recorded history, authorizes shadow use or establishes measured savings.

## Review sequence

1. **Qualify the evidence.** Under [launch acceptance](../../docs/launch-acceptance.md#replay-gate-and-access-boundary)
   and [#44](https://github.com/3rkes/ci-verification-layer/issues/44),
   survey 2–3 active public open-source repositories per launch language
   and require at least 500 distinct eligible PRs across TS/JS, Python and
   Go. Reconcile surveyed, eligible and outstanding counts by source and
   reason. Keep every observed miss visible, including partial evidence.
2. **Compare the same observations.** Bind the #4 baseline and candidate
   decisions to the same repository, PR, base/head, tested revision, runner,
   independent inventory and full-run attempt. Require complete decisions,
   skip reasons and independently recorded outcomes and durations for every
   test attempt. Reject mismatched or incomplete comparisons. Fail on any
   newly missed observation, even if another miss disappeared.
3. **Seek a separate owner decision.** A qualifying recorded comparison
   can be submitted for review. It cannot switch shadow on. Under
   [D6, D9, D11, D13 and D15](../../docs/decisions.md), the #33 bootstrap
   fixture and own-repository offline replay cannot satisfy #44. Live shadow
   remains a no-go without separate approval. Shadow would retain every
   normal full suite. Enabling selection or publishing claims requires
   separate review.

## How to count

Use the [shadow acceptance checks](../../docs/launch-acceptance.md#shadow-mode)
and [replay accounting rules](../README.md).

- Count distinct `(repository, PR)` pairs with complete matched comparisons.
  A retry, repeated delivery, another head or another run cannot add a PR.
- Within each decision, identify an observation by repository, head SHA,
  runner, run ID, run attempt, test ID and test attempt. Deduplicate identical
  deliveries. Preserve the original and flag conflicts as incomplete.
  A failed or errored skipped attempt counts once even if a retry passes.
  Compare the underlying observation identities across arms while retaining
  both decision IDs for audit.
- Report absolute missed occurrences, distinct affected PRs and the actual
  distinct comparable PR denominator separately. Show partial misses outside
  that denominator. With no comparable PRs, report no rate.
- Count each skipped test ID once per run and arm. Divide the sum of all
  omitted attempt durations in milliseconds by 60,000 for estimated aggregate
  test minutes avoided. Wall-clock time and billing require other evidence.

## Synthetic no-go — an incomplete full run

Start with [the two checked-in synthetic runs](../fixtures/history.json).
For this paper exercise only, remove observation 4 (`parser`) from
`synthetic/101`, mark its run incomplete and leave the independent inventory
unchanged. Keep `synthetic/102` intact.

| PR | Inspection | Expected treatment |
| --- | --- | --- |
| `synthetic/101` | Inventory requires `cache`, `api`, `parser`. The `parser` result is missing. Both arms skip `cache`. Observations 1 and 2 each failed for 15,000 ms. | Outstanding. Preserve **2 observed misses in each arm** on one partial PR. Their identities are `synthetic/101`, `full-1`, `cache`, observations `1` and `2`. |
| `synthetic/102` | Both arms run `cache` and skip `api`. Both tests passed. `api` took 60,000 ms. | One complete fixture comparison. Each arm skips one ID, estimates 1 test minute avoided and has 0 misses. |

Hand check: 2 surveyed = 1 comparable + 1 outstanding. Each arm has
**0 complete-cohort misses, 0 affected PRs / 1 comparable PR**, plus
**2 known partial misses on 1 outstanding PR**. The complete total for the
whole survey is unknown. The missing result cannot be supplied by another
run or a newer head. Redelivering observation 1 adds nothing. A distinct
passing retry would leave both failures counted.

**NO-GO.** The comparison is incomplete. The fixture also lacks the
recorded provenance and cross-language population required by #44.
Its one comparable fixture PR contributes zero recorded PRs. There is no
recorded rate. These partial counts are a review ledger. The replay CLI
rejects invalid evidence without emitting comparison metrics.

## Synthetic paper pass — closed, matched evidence

This constructed manifest describes what a complete packet would look like
if independently recorded. Every source, revision, decision and result below
is fictional. No collection or execution is needed.

| Source aliases | Runner | PRs per source, inclusive | Surveyed | Eligible | Outstanding |
| --- | --- | --- | ---: | ---: | ---: |
| `js-a`, `js-b` | Jest, Vitest respectively | 1–84 | 168 | 168 | 0 |
| `py-a`, `py-b` | pytest | 1–84 | 168 | 168 | 0 |
| `go-a`, `go-b` | go test | 1–84 | 168 | 168 | 0 |
| **Total** | | | **504** | **504** | **0** |

Use these expansion rules to inspect any row or reproduce the sums.

- Assume six active, approved public projects for this scenario only.
  Each source alias `s` has fictional source URL `https://example.invalid/s`
  with `s` replaced by the alias. Capture date is 2026-12-15 UTC.
  Assume normalized manifest redistribution only, with no raw reports
  retained. A real review needs verified source-specific rights, capture
  provenance and repeatable read-only retrieval instructions.
- For each alias and PR number `n`, let `k = s/n`. The manifest maps `k`
  to unique immutable base `B-k`, head `H-k`, tested tree `H-k`, changed
  path `src/core`, runner from the table, inventory `I-k`, run `R-k`,
  run attempt 1 and report `E-k`. These symbols stand for exact bindings
  in the exercise. Real evidence requires verifiable revisions and report
  provenance.
- Independent inventory `I-k` contains `core` and `extra`. Complete measured
  coverage in this scenario associates `core` with `src/core` and `extra`
  only with `src/other`. Neither test has a recent failure or an always-run
  override. Assume no fallback condition. Before outcomes arrive, the
  fictional #4 baseline decision `B4-k` runs both tests. Candidate `C-k`
  runs `core` and skips `extra` with stored reason “coverage disjoint from
  changed path.” These are assumed decisions for this example.
- The same independently supplied full report `E-k` serves both arms.
  `core` attempt 1 passed in 30,000 ms. `extra` attempt 1 passed in
  60,000 ms. No retries, conflicts, missing tests or missing coverage.
  Nothing is excluded.

For example, `py-b/84` binds both decisions to `H-py-b/84`, pytest,
`I-py-b/84`, `R-py-b/84` attempt 1 and `E-py-b/84`. The only omitted
observation is passing `extra` attempt 1. Its estimated contribution is
60,000 / 60,000 = 1 test minute.

| Simulated arm | Skipped IDs across runs | Estimated test minutes avoided | Miss occurrences | Affected PRs / comparable PRs |
| --- | ---: | ---: | ---: | ---: |
| #4 baseline | 0 | 0 | 0 | 0 / 504 |
| Candidate | 504 (`extra` once per run) | 504 | 0 | 0 / 504 |

Hand check: 6 × 84 = 504 distinct repository/PR pairs. Both arms use all
504 identical reports. Candidate omitted duration is 504 × 60,000 ms.
Both miss sets are empty, so the candidate introduces no new miss.

**PAPER PASS for the hypothetical evidence review only.** All required
fields and population checks are satisfied by assumption. The exercise
supplies **zero recorded comparisons**, no measured rate and no activation
approval. No actual #44 qualification follows.

As a sensitivity check, change `extra` on `py-b/84` to failed and add a
passing retry. The candidate now misses `C-py-b/84`, `py-b`, `H-py-b/84`,
pytest, `R-py-b/84`, run attempt 1, `extra`, test attempt 1. Baseline
misses none. That is **1 new occurrence, 1 affected PR / 504 comparable
PRs**. The gate fails despite the retry and regardless of the aggregate
target. Moving an existing miss to a different observation likewise fails
even when totals match.

## Boundary after review

A separately authorized shadow rollout would need the App’s own advisory
check on the evaluated head and a 14-day reconciliation of surveyed,
compared and outstanding PRs, reasons, misses, estimated minutes and
confidence evidence. Late evidence belongs to its original window.
Missing, late or incomplete nightly full runs remain outstanding under
[D8](../../docs/decisions.md#nightly-full-suite). Uncertainty keeps the
normal full suite in place.

This note changes no selector, workflow, permission or deployment. It
authorizes no collection, execution, publication or activation.
