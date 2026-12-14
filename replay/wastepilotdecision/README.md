# D14 offline verdict review

Use this checklist from a checkout to review a synthetic waste-report narrative. The verdict applies to the example only. Real 30-day history coverage, report correctness on that history and end-to-end delivery in under 15 minutes remain unverified.

## Review steps

- [ ] Open [TestSnapshots](../../services/wastereport/exactdurationrender/render_test.go). For each case below, read the input projection first. Write down the observed row count, whether the full population is known, and which duration and coverage statements the inputs support.
- [ ] In the [native snapshots](../../services/wastereport/exactdurationrender/snapshots/), open **both** the named `.txt` and `.json` files. Compare cohort, counts, seconds, billing and coverage field by field with the handwritten expectation. Missing either report, disagreement between views or an unsupported zero prevents a passed verdict. Record the affected fields and retain supported observations.
- [ ] For the independent clock check, open the [phase receipt](../wastephaseclock/fixture.json). Check a single invocation ID, start before first read, and completion of both durable outputs by end. Subtract start from end and compare with the strict 900,000 ms limit. Keep setup separate. A receipt from a different fixture cannot establish delivery of these snapshots.
- [ ] Record the synthetic verdict and unresolved evidence. Use only the checked-in inputs, reports and receipt. Review requires no collection or external artifacts.

## Worked verdicts

| Handwritten check | Passed narrative: `verified-empty` | Partial narrative: `partial-empty` |
| --- | --- | --- |
| Input | Complete traversal, empty job list | Empty job list, completeness unverified |
| Jobs | 0 observed, 0 in full cohort | 0 observed, full cohort unknown |
| Duration | Empty complete sum gives 0 observed and 0 full seconds | Observed seconds and full seconds both unknown |
| Timed and priced coverage | Both not applicable; denominator is empty | Both unknown |
| Actual billing | Unknown | Unknown |
| Review of native outputs | Both reports match; JSON uses numeric zero for counts and durations and null for billing | Both reports match; JSON retains numeric zero only for observed rows, null for full count, seconds and billing. Text renders those null fields as unknown |

**Passed example.** The explicit completeness flag supports the empty population and its zero duration. Both native reports substantiate this synthetic narrative.

**Partial example.** Removing proof of completeness leaves the same zero rows in hand. Both reports correctly preserve the gaps. A proposed narrative of “zero jobs and zero seconds for the window” fails review.

**Clock arithmetic.** In `synthetic-report-1`, start is 1,000 ms and first read is 5,000 ms. Text becomes durable at 900,998 ms, JSON at 900,999 ms and end is 900,999 ms. Elapsed time is 899,999 ms, one millisecond inside the fixture limit. The separate 1,200,000 ms connection setup is outside this invocation. This hand calculation proves the synthetic boundary only. Neither worked verdict establishes real timing acceptance, billing or savings.
