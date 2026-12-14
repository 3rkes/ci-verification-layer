# P1 empty-roster proof review

This paper control checks how roster evidence changes the waste report for one synthetic repository, `fixture/roster`, over the half-open UTC interval [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z). Every observation below belongs to that scope. The review starts with an evidence ledger independent of the renderer's completeness flag. It covers counts, duration and pricing only.

## Evidence ledger

| Case | Parent discovery and retention | Attempt-specific and run-wide job listings | Timing and pricing evidence |
|---|---|---|---|
| E, proven empty | All in-window and relevant older parents covered, retention verified | Both terminate, each yields the empty set | No rows |
| U, unproven empty | Same as E except coverage of older parents is unknown | Both terminate for all discovered parents, each yields the empty set | No rows |
| T, complete all-untimed | Same proof as E | Both terminate and identify exactly jobs A and B of run R, attempt 1 | A and B start inside the window and each lacks an end. A carries a pricing flag. B does not. |

## Reproduce by hand

1. For each ledger row, count distinct observed identities. Record that count even if parent discovery is incomplete. Establish full membership separately by checking discovery, retention, termination and agreement of both identity sets.
2. Count measured durations and sum their seconds. With zero measurements, record zero seconds only for a proven empty set. Full duration requires full membership and a duration for every member. A priced row requires a measured duration and a pricing flag. The ledger supplies no monetary amount.
3. Compare each field against the table below, independently for a proposed native text report and its JSON counterpart. Read a numeric unknown as literal `unknown` in text and `null` in JSON. Coverage entries are strings in both. Check the numeric zeros as numbers in JSON. Reject an omitted field.

| Case | Cohort | Observed rows | Full cohort total | Observed seconds | Full duration (seconds) | Timed / observed | Priced / observed | Actual billing |
|---|---|---:|---:|---:|---:|---|---|---|
| E | verified empty | 0 | 0 | 0 | 0 | not applicable | not applicable | unknown |
| U | partial empty | 0 | unknown | unknown | unknown | unknown | unknown | unknown |
| T | complete | 2 | 2 | unknown | unknown | 0/2 | 0/2 | unknown |

E has an empty sum over a proven complete set. U has exactly the same observed identities, but a retry of an older parent could have an in-window job. T has two verified members and zero measurements. Neither missing end establishes a zero-second job.

## Negative controls

Hand-copy the expected pair for each case and introduce one change at a time in only one format. Check the altered field against the evidence ledger and repeat with the formats swapped.

- E with an unknown observed count fails because both terminal listings yielded zero rows. E with unknown full seconds also fails because the proven roster has no members.
- U with any numeric full total or a zero-second observed subtotal fails because older-parent coverage is missing. U with an unknown observed count loses a verified observation.
- T with zero seconds in either duration field fails because neither end was measured. Dropping either job fails the observed and full count checks even though measured time is unchanged. Reporting priced coverage of 1/2 counts an untimed flag.
- For every case, replacing unknown billing with a price, including zero, fails. A correct companion format cannot repair the changed field.

## Pinned basis

The [acquisition design](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/adapters/ci/wasteacquisitiondesign/README.md) supplies the dual-listing and older-parent proof conditions. The [offline renderer](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/services/wastereport/exactdurationrender/render.go) supplies the names and encodings of both native views. It consumes a precomputed completeness flag. Scope binding and retry provenance remain separate handoff questions in [#655](https://github.com/3rkes/ci-verification-layer/issues/655) and [#667](https://github.com/3rkes/ci-verification-layer/pull/667). This review establishes no end-to-end P1 verdict.
