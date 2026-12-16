# D14 private test result and verdict handoff

Design only. [D14](../../docs/decisions.md#d14--one-public-waste-report-acceptance-run) limits issue and PR run information to the [P1 acceptance verdict and timing](../../docs/product.md#1-waste-report). A failed preflight leaves delivery time unmeasured. A passing preflight permits planning only.

## Public fields

Build a fresh object from this allowlist. Never serialize the private checklist.

| Field | Rule |
| --- | --- |
| `verdict` | Required. `PASS` only when both repositories meet every acceptance check. Otherwise `FAIL`, including when required proof is missing. |
| `elapsed_ms` | Integer milliseconds from a valid, complete delivery receipt. Required for `PASS`. Omit when unmeasured, including a preflight stop. Never substitute zero, setup time, a forecast or a timeout limit. |

A measured failure may carry its verified elapsed time. Exactly 900,000 ms fails the strict deadline. Keep explanations, identities, counts, timestamps, reports, diagnostics and evidence references out of the handoff.

## Local proof checklist

Keep this worksheet private and uncommitted. Mark each check `verified`, `failed` or `unknown`. Leave unobserved checks `unknown` and record the reason locally. A `FAIL` can mean acceptance was unproven.

- [ ] Confirm #391 and #392 readiness, the D14 target and control roles, one fixed shared 30-day UTC window and anonymous read-only scope with no CI changes. Check the bounded request plan against remaining quota. Stop on insufficient, depleted or unknown budget. Schedule no retry.
- [ ] For each role, verify retention, older-parent coverage and terminal pagination. Independently recount and compare the exact run, attempt and job rosters. Mark mismatches unknown even if counts agree. Follow D14’s local retention limits.
- [ ] Independently recompute supported totals and compare both durable text and JSON reports with the expected P1 fields. Distinguish observed activity, modeled opportunities, actual billing and unknowns. An incomplete listing cannot prove an empty population.
- [ ] Bind both reports and the clock to the same invocation. Check one monotonic millisecond scale, start before first read, both durable completions after first read and by end. Exclude connection setup. Require `end − start < 900000`. Missing or unrelated receipts leave timing unmeasured.

## Paper checks

All values below are fabricated. Cover the expected objects, work through the checklist and compare the complete field sets.

### Negative · insufficient quota before collection

Use the 30-run case in the [preflight tests](../../adapters/ci/wasteanonymousbudget/preflight.test.js). The [forecast](../../adapters/ci/wasteanonymousbudget/preflight.js) counts one discovery page, two one-page traversals per run and no older controls. That gives `1 + 30 × (1 + 1) = 61` requests against 60 remaining. Planning fails. Capture is unobserved, no retry is scheduled and roster, reports and delivery receipt are missing. The entire expected handoff is `{"verdict":"FAIL"}`.

### Positive · synthetic complete delivery

For this paper case alone, stipulate readiness and unchanged CI. Give each role one discovery page, one parent with one attempt, two one-page traversals and no older controls. The combined plan costs `2 × (1 + 1 + 1) = 6` against 60 remaining.

Fix `[2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)` for both roles. Stipulate complete retention, exhaustive discovery and terminal listings. For each role the independent inventory lists its sole parent, attempt 1 and no jobs. Both traversals return that same roster. The empty sum gives zero job-seconds. Check the [text](../../services/wastereport/exactdurationrender/snapshots/verified-empty.txt) and [JSON](../../services/wastereport/exactdurationrender/snapshots/verified-empty.json) expectations for each role. Observed and full counts and seconds are zero, coverage is inapplicable and billing remains unknown. Stipulate all other required report fields independently checked and consistent.

On paper, assign both roles’ results to one paired report invocation with the [synthetic clock](../wastephaseclock/fixture.json) offsets. Start at 1,000, first read at 5,000, text durable at 900,998, JSON durable and end at 900,999 ms. Both outputs finish by end. Excluding setup gives `900999 − 1000 = 899999` ms. The expected handoff is `{"verdict":"PASS","elapsed_ms":899999}`.

The paired invocation is invented. As the [offline verdict review](../wastepilotdecision/README.md) explains, the separate snapshots and clock do not prove delivery together. Remove that stipulation and timing is unknown. No real capture, independent recount, report correctness or end-to-end timing is established here.
