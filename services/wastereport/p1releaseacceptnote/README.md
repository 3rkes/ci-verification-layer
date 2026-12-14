# P1 native report acceptance note

Offline review for #690. All examples below are synthetic. Use main commit `963b64ac7cd5a4301f150ea1ff37e120350ff167` for the paths below. The [handoff proposal](../../../docs/waste-evidence-handoff-proposal.md), [reader review](https://github.com/3rkes/ci-verification-layer/issues/655#issuecomment-7702180922) and [renderer review](https://github.com/3rkes/ci-verification-layer/issues/655#issuecomment-7702380694) define the expected semantics. The exact duration wire type remains open.

## Unit and hand-worked controls

Use an independently issued request for synthetic repo A with November UTC bounds [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z). Compare each execution against the private expected repository, run, attempt and job identity, job start and source evidence before summing. Include starts at the lower endpoint and one nanosecond before the upper endpoint. Exclude starts at the upper endpoint. Collapse identical redelivery only.

| Input change | Expected observation in each native view, or reason to reject the pair |
|---|---|
| Partial roster, verified first attempts of 7 s and 5 s | 12 s observed, 0 s observed retry, 2/2 timed, unknown full duration. A verified retry of zero length also contributes exactly zero. |
| Remove attribution on the measured 5 s row | Still 12 s and 2/2 timed. Text says retry unknown. JSON contains an explicit null retry. An omitted key or default zero fails. |
| Substitute repo B, or independently shift the end by 1 ns at equal totals | Scope disagreement with the request rejects before accepted output. Reject excess precision before parsing if a nine-digit contract is selected. |
| 999,999,999 ns first plus 1 ns retry | Exactly 1 s observed and 0.000000001 s retry. Removing attribution gives unknown retry. Adjacent totals 9007199254740992 and 9007199254740993 ns must remain distinct in both views. |
| Five deliveries, four unique executions: 61 s first, 2 s verified retry, missing end, reversed interval | Four rows, 2/4 timed, 0/4 priced, 63 s observed, 2 s observed retry. Full count, duration, retry and billing unknown. Dropping either untimed identity or substituting an equal-duration attempt fails roster reconciliation even with identical seconds. |
| Add 3 s measured without attribution to the timed 61 s and 2 s | 66 s observed, unknown exact retry. The verified 2 s is a lower bound. Making this extra row untimed restores 63 s observed and 2 s observed retry. |
| Confirm exhaustive discovery including older parents, retention, and both job listings with a present empty roster | Complete-empty permits zero rows, duration and retry. Remove proof and completeness fails. Explicit partial-empty retains zero rows with unknown durations. An all-untimed nonempty roster also has unknown duration and retry. |

## Native evidence on main and reproduction

The independent [capture expectations](../../../cli/wastereportcapture/acceptance.py) pin delivery count, identities, attempt evidence, durations and reasons. The [legacy renderer fixture](../exactdurationrender/fixtures/november.json) is a separate projection. It even labels its repo differently from the capture. Equal totals cannot join these inputs. Inspect both November snapshots separately from repository root:

```sh
git show 963b64ac7cd5a4301f150ea1ff37e120350ff167:cli/wastereportcapture/acceptance.py
git show 963b64ac7cd5a4301f150ea1ff37e120350ff167:services/wastereport/exactdurationrender/fixtures/november.json
git show 963b64ac7cd5a4301f150ea1ff37e120350ff167:services/wastereport/exactdurationrender/snapshots/november.txt
git show 963b64ac7cd5a4301f150ea1ff37e120350ff167:services/wastereport/exactdurationrender/snapshots/november.json
```

Hand-recount 61 + 2 = 63 and two measured of four unique rows. In text, check “Observed seconds: 63”, both coverage fractions and explicit unknown full duration and billing. Independently decode JSON: observed_seconds is numeric 63, observed_rows is 4, coverage strings are “2/4” and “0/4”, full_cohort_total, full_duration_seconds and actual_billing are present nulls. Inspect the complete field lists: both lack the repo, bounds and observed retry. These legacy snapshots pass the subtotal control and fail evidence-aware native acceptance. The 2 s from capture cannot fill either view.

## Integrated synthetic criterion

For a future offline invocation through the reader, accounting and evidence-aware renderer, independently pin request scope, private roster, traversal proof and expected values above before running either renderer view. Require text to name the subject, exact bounds and endpoint semantics, coverage, duration units, observed and full values with explicit unknowns. Independently decode untouched JSON and check the same facts by required key, exact type and value. Reject raw identity canaries in either view. Reject unsupported envelopes and legacy fallback, including at the direct package entry point.

Stage text and JSON privately. Bind each generation receipt to this invocation and its native bytes. Swap in byte-identical JSON from another invocation: pairing must fail. Omit an endpoint from just one format: semantic verification must fail even if the other format and receipt are correct. A failed second write, sync or reopen also leaves the whole staged result ineligible. This note exercises hand calculations and stored synthetic snapshots only. It supplies no integrated run or measured real timing.

## Eventual real timing and disclosure

Follow [D14](../../../docs/decisions.md) and the [acquisition design at its reviewed head](https://github.com/3rkes/ci-verification-layer/blob/6824e2fafba92907ec5ab860537547e045426b1c/adapters/ci/wasteacquisitiondesign/README.md). Real collection requires separate readiness of #391/#392 and authorization. One cold monotonic interval starts before setup or preflight, covers the large public target and this repo as control over identical fixed 30-day UTC bounds, both listings, reconciliation, accounting and rendering. Stop after final installation, directory sync, reopen and independent durable verification of both formats for each scope. Require complete correct coverage and elapsed time strictly below 900 s. With every other gate satisfied, hypothetical 899.999 s passes and 900.000 s fails. A fast partial report fails. Unit runtime and integrated synthetic runtime cannot qualify.

For an authorized real run only the P1 Done-when pass/fail and timing may leave the local evidence directory for an issue or PR. Scope, counts, identities, diagnostics, native artifacts, receipts and digests stay local. This note issues no D14 verdict.
