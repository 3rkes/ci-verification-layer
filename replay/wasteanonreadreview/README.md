# Audit an anonymous waste-report read

Design only · #635 · Synthetic examples · Hand review

[D14](../../docs/decisions.md#d14--one-public-waste-report-acceptance-run) governs this checklist. The [acquisition design from #667](../../adapters/ci/wasteacquisitiondesign/README.md) supplies the example page plan. The [bounded reader](../../adapters/ci/wastehistoryfetch/reader.go) explains the local limits. The [P1 product criterion](../../docs/product.md#1-waste-report) requires a correct report in under 15 minutes without CI changes.

A matching report total cannot establish authorized access, complete history or safe handling. Review each independently. **Reject** a known violation. Mark missing or conflicting evidence **unknown** and withhold a pass. Record both findings when they coexist. A clean request audit alone cannot establish P1 success.

## Audit checklist

- [ ] **Authority and scope.** Establish readiness of #391 and #392 and that the single D14 standalone invocation remains unused. Bind one large public open-source target, preferably previously screened under #44, and this repository as control. Fix the same 30-day UTC interval for both before collection. Reject extra subjects, changed bounds, warm-up collection, repeat invocations or borrowed replay permissions.
- [ ] **Transport.** Check the effective transport, including middleware, against anonymous HTTPS GETs to the public GitHub REST host for the two scoped run and job listings only. Validate every continuation before dispatch. Reject ambient or explicit authentication, credentialed proxies, redirects outside scope, raw content, archives, logs, artifacts, writes or unrelated reads. Exclude installations, app access, code execution, maintainer contact, workflow changes and paid tooling.
- [ ] **Every dispatch.** Establish a bounded plan and verified remaining anonymous capacity for the whole invocation. Compare the planned pages with an independent count at the outbound boundary, including probes, empty pages, failures and retry attempts. Charge before dispatch across both subjects and both passes. Disable automatic retries and redirects. Reject hidden sends even if successful logical page counts agree. Stop on exhausted capacity, invalid continuation, rate refusal or deadline. No reset wait, authentication fallback or second run.
- [ ] **Independent coverage.** For each subject, establish retained coverage back through every older parent capable of an in-window job. Check deletion, expiry, search caps, stable membership and terminal pages. Discover parents afresh for the recount. Compare collection’s attempt-specific listings with independent run-wide `filter=all` pages. Verify exact scoped run IDs, evidenced attempts including empty attempts, and job IDs with unique attempt membership. Compare before filtering by validated job start in `[start,end)`. Collapse identical duplicates only. Missing, extra, ambiguous or conflicting entries leave the affected roster unknown. Matching totals or two empty pages cannot prove historical coverage.
- [ ] **Private handling.** Inspect transport, error paths, caches, traces and output destinations without requesting raw traffic. Project responses in memory. Keep only normalized run, attempt and job IDs, statuses, conclusions, timestamps and runner labels in the local capture. Reject retained raw bodies, headers, names, logins, messages, logs or source. Keep capture, derived results and diagnostics private and local. Never commit them. Reject any issue or PR disclosure beyond P1 Done-when pass/fail and timing, including counts, identities, digests and attachments.
- [ ] **Separate acceptance check.** Require verified complete reports for both subjects, no CI change and cold elapsed time strictly below 900 seconds through durable verification of both native forms. Exactly 900 seconds fails. A timing or accuracy result cannot cure a scope violation.

## Request summary A — synthetic exact fit

Assume readiness, unused authority, anonymous transport, private handling and independently verified capacity of 20 with no probe. `T` and `C` represent the target and control. Both use `[2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)`. Assume proof for both passes that October 1 is a sufficient lower bound, no relevant history disappeared, and all partitions are stable, uncapped and terminal.

| Dispatches | Listing | Page calculation | Remaining |
|---|---|---:|---:|
| 1–3 | T collection discovery | November 1 + older 2 | 17 |
| 4–7 | T attempt jobs | 10/1 × 1 + 10/2 × 2 + 11/1 × 1 | 13 |
| 8–9 | C collection discovery | November 1 + older 1 | 11 |
| 10 | C attempt jobs | 21/1 × 1 | 10 |
| 11–13 | T fresh discovery | November 1 + older 2 | 7 |
| 14–16 | T all-attempt jobs | 10 × 2 + 11 × 1 | 4 |
| 17–18 | C fresh discovery | November 1 + older 1 | 2 |
| 19–20 | C all-attempt jobs | 21 × 2 | 0 |

Read each `×` as pages for that run or attempt. Both older T pages deliver identical parent `10` through distinct valid page positions. Both older C searches cost one terminal empty page each. The two C jobs fit one attempt page and two run-wide pages.

For a concrete paper comparison, take the following invented memberships. The right column represents a fresh observation with independently evidenced attempt assignments.

| Subject/run | Attempt pages | Run-wide pages |
|---|---|---|
| T/10, created October 12 | 1 → {101}, 2 → {102}, {103} | {101→1, 102→2}, {103→2} |
| T/11, created in November | 1 → {111} | {111→1} |
| C/21, created in November | 1 → {211, 212} | {211→1}, {212→1} |

Let `101` start in October, `102` start exactly at the lower bound and finish two seconds later, and all remaining jobs start inside November. Both passes yield T `{10/2/102, 10/2/103, 11/1/111}` and C `{21/1/211, 21/1/212}`. A November-only parent search would lose both T/10 executions.

Discovery costs `3 + 2 + 3 + 2 = 10`, collection jobs cost `4 + 1 = 5`, and recount jobs cost `3 + 2 = 5`. The independent outbound count is 20, with no other sends. Request 20 is terminal. The reader treats equality with its local request or page limit as partial. For seven and three collection calls, use paper limits of eight and four respectively, with a page limit of three for a terminal second page. Local headroom never increases the shared 20.

**Finding — synthetic request audit passes under the stated assumptions.** No measured P1 result follows.

## Request summary B — synthetic matching totals, rejected

Keep A’s returned rows and report arithmetic. The logical summary still shows 20 pages. The outbound counter shows a failed first send for logical page 6 followed by an automatic retry. The transport also used ambient authentication, retained a raw response in a debug trace, read an unrelated artifact and included a job count in a public issue draft. Neither subject has evidence that older eligible parents survived retention.

| Independent check | Hand result |
|---|---|
| Dispatches | `20 + 1 failed send + 1 artifact read = 22`. The retry alone requires 21. A working meter would stop before send 21. |
| Scope and handling | Reject the hidden retry, credential use, raw trace and unauthorized artifact read individually. Reject the draft before publication even if its count is correct. |
| Roster | Both visible lists still agree. An omitted older parent could have a November job absent from both. Whole-window membership and totals remain unknown for each subject. |

**Finding — reject the request audit and withhold P1 success.** Removing every traffic and disclosure defect still leaves coverage unknown without older-parent evidence. Conversely, restoring retention proof cannot excuse any prohibited send or disclosure.

For a further arithmetic check, 19 available slots cannot cover A. A chargeable probe with 20 available leaves 19. A continuation on page 20 requires an unavailable slot. In each case refuse the known shortfall before starting or stop before the excess dispatch.

## Evidence limits

All identities, pages, capacities and outcomes above are fabricated. D14 specifies no universal 20-request allowance. Provider semantics, remaining capacity, retained history, readiness, actual transport behavior, native outputs and timing are unverified. This note authorizes no collection, publication, activation or merge.
