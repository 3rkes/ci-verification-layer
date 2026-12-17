# Standalone waste report verification

This is the acceptance contract for #1480 and #1489 under [the #1456 timing proposal](https://github.com/3rkes/ci-verification-layer/issues/1456#issuecomment-7805324355) and [D14](decisions.md#d14--one-public-waste-report-acceptance-run). It authorizes no collection or execution. Native readiness (#391 and #392), Dot 3 and Dot 5 review, Lead clearance and all existing holds remain in effect. Synthetic provenance (#283) cannot establish acceptance.

## Fix the comparison before collection

Offline, bind the target and control to their expected repositories and one shared 30-day UTC window `[start, end)`. Include the start and exclude the end. Pin the independent recount plan, anonymous request budget covering both roles and recounts, and fresh destinations for each original text and JSON report. Admission cannot infer an inventory. An offline refusal produces no acceptance result.

## Verify each role independently

1. Compare the collected run, attempt and job identities with an independent recount for that repository and window. Compare exact membership and parent relationships, including untimed jobs. Equal counts or equal durations can hide omissions. An unavailable, partial or mismatched inventory is unknown and cannot pass.
2. Independently derive the exact observed duration and verified retry subtotal from the bound evidence. Count each timed job once and include its duration in the retry subset only with verified retry attribution. Never add the subset to the total. Missing or unsupported retry evidence means unknown, even when observed duration is known. Accept zero only when the evidence establishes zero.
3. Close both outputs, then reopen and parse each original renderer artifact separately. Compare each view directly with the trusted scope and independent amounts. Both must carry the exact repository, both UTC bounds with the correct inclusivity and the exact verified retry subtotal. Reject wrong scope with the same total, a stale peer even if its bytes match a prior report, or any disagreement. Never rewrite a view, derive one from the other or fill a gap from a manifest, digest or in-memory model.
4. Check known, timed and priced coverage and traversal status against the evidence in each view. Preserve missing and invalid timestamps as distinct omissions. Keep unsupported full totals and billing unknown. An omitted optional value conveys no numeric claim. A missing, malformed or unknown required value fails verification even if both formats agree.

## Use one elapsed interval

Start one monotonic clock immediately before the first history request. Include both traversals, recounts, accounting, rendering, closing, reopening and all independent checks. Never pause or reset between roles or formats. Take the final reading only after verification of target text, target JSON, control text and control JSON is complete.

PASS requires all checks to succeed and unrounded elapsed time strictly below 900 seconds. Missing or invalid timing cannot pass.

| Render complete | Verification complete | Verdict |
| --- | --- | --- |
| 899,990 ms | 899,999 ms | PASS only if all evidence checks pass |
| 899,990 ms | 900,000 ms | FAIL even if every report field is correct |

For an authorized run, disclose only the overall P1 pass/fail verdict and elapsed time (or elapsed unavailable). Keep underlying results and captures local under D14. Never publish per-role details, inventories, amounts, artifacts, traces or intermediate timings.
