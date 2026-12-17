# Offline admission for the standalone waste report

This design for #1557 defines what #1490 must check before any network
access. [D14](decisions.md#d14--one-public-waste-report-acceptance-run)
limits acceptance to one separately cleared invocation. No source is selected
here. Admission alone grants no authority to collect or claim P1.

## Decide offline

Require all of the following from trusted local inputs before calling a
collector. Refuse on missing, ambiguous or conflicting evidence. Refusal
means zero network calls, including quota probes, no report, no timer start
and no acceptance verdict. Never infer a roster from a budget.

1. **Exact request.** Verify trusted approval and unused one-run authorization
   for this exact plan. Match the approved repository identity to each role.
   The subject is one approved large public OSS repository. The control is
   this project. Reject aliases of the same repository, swaps, omissions or
   extra targets. Bind both roles and both passes to the same predetermined
   UTC instants `[start, end)`, exactly 30 days apart. Include the start,
   exclude the end and reject drift, rounding or a rolling window.
2. **Independent recount.** For each role plan a complete paginated run
   listing, every attempt including retries and all job pages per attempt.
   Plan an independent recount using the same approved scope. The passes
   must share no roster seed, stop rule or inference of terminal pages.
   Each must establish exhaustion independently.
3. **Anonymous quota.** Require an independently justified upper bound for
   each traversal covering pagination, subdivisions, detail calls and any
   allowed repeats. Require a fresh trusted local quota receipt bound to
   the intended anonymous request origin with available units and reset
   time. Check freshness against trusted time. Refuse stale, expired,
   unknown or mismatched evidence without probing. The sum of subject
   listing, subject recount, control listing and control recount must fit
   the available units. Refuse unknown caps or incomplete coverage. Never
   rely on a future reset, authentication or truncation.
4. **Output plan.** Bind four empty private local slots, one per repository
   role and native format (text and JSON). Verify writable parents and
   distinct resolved destinations. Refuse existing files, aliases, swaps
   or uncertain writability. Admission creates or reserves no files.

## One elapsed interval and one decision

The standalone invocation supervisor starts one monotonic clock **after
offline admission, immediately before the first history request**. Include
both repositories, both independent recounts, accounting, rendering, close,
reopen and independent verification of every native text and JSON output.
Stop only after the last verification. Never restart at the Dot 3 to Dot 5
handoff. An invalid or missing clock makes elapsed time unavailable and
cannot pass. Require strictly less than 900 seconds. Rendering at 899,990 ms
and finishing verification at 900,000 ms fails. At 899,999 ms all evidence
must still pass.

Only after collection compare the independent rosters per role by complete
sets of run IDs, run/attempt identities and run/attempt/job identities.
Equal counts or durations cannot prove equal membership.

Only the timed writer exclusively creates each file. Fail closed on any
collision without overwriting or releasing and recreating a destination.
The supervisor owns all four original handles and retains them while the
writer closes its streams. For the [#1561 verifier](https://github.com/3rkes/ci-verification-layer/pull/1561),
the supervisor supplies the original monotonic start and read-only access
to the retained references keyed by invocation, role and format. Compare
each independently reopened file with its original handle before trusting
its contents. Lost custody or changed identity fails verification.

Check each untouched view against its own trusted repository, exact bounds,
observed duration, verified retry subtotal and basis, known job count,
timed and priced coverage, completeness and unknowns. Retries are included
in observed time. Neither the other view nor a manifest can supply missing
fields. Missing retry evidence differs from verified zero. Keep partial
observations explicit. Absent history, incomplete traversal, quota exhaustion
or a roster mismatch leaves completeness and unsupported totals unknown.
Never substitute zero or certify a pass with missing required evidence.

## Fixed offline controls

Use fictional role tokens S (subject) and C (control) and the interval
`[2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)`. These are paper examples
with no calls or measured results.

- **Admit.** Both roles match an unused synthetic authorization and approval. Each of four independent
  traversals has a complete synthetic bound of one run page, one attempt
  page and one job page, with no other calls. Twelve requests fit twelve
  available on a matching synthetic origin receipt issued at 00:00 UTC
  on December 1, 2026, checked immediately and resetting at 01:00 UTC. S and C each have separate fresh writable text and JSON slots.
  Only the plan passes.
- **Refuse quota.** Change only the allowance to eleven. The final recount
  cannot fit. Make zero calls.
- **Refuse alias.** Restore twelve and resolve C's JSON slot to S's text
  destination. Make zero calls even though the names differ.
- **Reject same-path substitution during verification.** In the synthetic
  admitted case, replace S's text file after writer close with a different
  file at the same path containing identical bytes. The reopened identity
  differs from the retained handle. Verification fails even with matching
  content. This control models a timed failure, separate from admission.

## Remaining decision and holds

Dot 3 and Dot 5 still need Lead agreement on the #391/#392 invocation and
verdict contract for #1490 and #1480. Decide how the supervisor hands off
the original clock, trusted role and scope, independent roster and retry
evidence, and same-invocation native output identities to the verifier,
and which verified fields determine its verdict. This document defines no
schema or transport. #283 synthetic provenance cannot replace acceptance.

D22 closed #408 unmerged. It is historical only and provides no approved route.
Implementation and acceptance remain gated on #391/#392
readiness and separate clearance. Preserve the merge hold and replay limits.
D14 allows only anonymous read-only public GitHub REST access when cleared.
No authentication, installs, CI changes, repository writes, OSS code
execution, maintainer contact or paid tooling. Keep captures private, local
and uncommitted. Retain only normalized run, attempt and job IDs, statuses,
conclusions, timestamps and runner labels. Exclude names, logins, messages
and logs. Only P1 pass/fail and elapsed time (or unavailable) may appear in
an issue or PR for an authorized run.
