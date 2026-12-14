# Anonymous standalone P1 acquisition design

**Issue #614 · Design only**

This design starts at `main` commit `ff16d8f23245322f9f07c36d440ad4115c898ea0`. It describes one future, explicitly selected acquisition that feeds the existing history reader, accounting, and native renderer. D14 conditions that run on #391 and #392 being ready. The exact implementation still needs regular review. #381 and #390 landed. #391 and #408 remain untouched. [Issue #614](https://github.com/3rkes/ci-verification-layer/issues/614) · [D14 at the reviewed revision](https://github.com/3rkes/ci-verification-layer/blob/ff16d8f23245322f9f07c36d440ad4115c898ea0/docs/decisions.md#d14--one-public-waste-report-acceptance-run)

## Invocation and scope

| Input | Fixed value for this hand-worked example |
|---|---|
| Named target | `example-fictitious/clockwork-orchard`, an invented public project |
| Control | `3rkes/ci-verification-layer`, represented solely by invented rows |
| Start for both | `2026-11-01T00:00:00Z`, inclusive |
| End for both | `2026-12-01T00:00:00Z`, exclusive |
| Membership | A job execution whose validated UTC start falls within those bounds |

One invocation binds both repository identities, both UTC endpoints, the reviewed provider contract, one shared request allowance, one deadline, and private local output destinations. The caller selects acquisition explicitly and supplies the bounded read-only transport. The existing offline capture always constructs its replay transport. Missing input, an unknown fixture, replay exhaustion, or an offline error terminates that invocation. None selects a network transport.

The proposed provider boundary permits anonymous HTTPS GETs only to the reviewed GitHub REST host, repository scopes, and approved run/job listing routes. Validate pagination destinations before dispatch and reject redirects outside the request contract. Disable credentials, ambient authorization, automatic retries, and response logging. D14 grants no installation, source checkout, third-party code execution, repository write, workflow change, or paid capacity.

## Reuse the reader

`wastehistoryfetch.ListJobAttempts` already accepts a query, an injected `http.RoundTripper`, a retention flag, and request, page, and elapsed bounds. It traverses runs and attempt-specific job pages, reconciles duplicate execution keys, filters on job start, and retains known in-window identities with an invalid end. #390 invokes it against `history.invalid` and writes a fixture-specific capture. Its fixed repository, fixed page envelope, required workflow field, and fixture assertions are implementation constraints. Merely replacing the host would neither support the provider response nor satisfy D14. [Reader at the reviewed revision](https://github.com/3rkes/ci-verification-layer/blob/ff16d8f23245322f9f07c36d440ad4115c898ea0/adapters/ci/wastehistoryfetch/reader.go) · [Offline capture at the reviewed revision](https://github.com/3rkes/ci-verification-layer/blob/ff16d8f23245322f9f07c36d440ad4115c898ea0/cli/wastereportcapture/main.go)

The smallest proposed extension gives the existing bounded traversal an explicitly scoped, versioned provider projection behind its injected transport. The transport charges every outbound page before dispatch. A separate recount uses fresh run discovery and run-wide job enumeration through that same meter. It never replays the collector’s pages or derives its expected roster from accounting output. The two traversals share limits and scope while keeping independent observations.

## Discovery and reconciliation

For each repository and each listing, discover parents created during the window **and** parents created earlier that could have an in-window attempt. A run created October 12 can have a job starting November 1. A query restricted to November creation dates loses that job before accounting sees it.

The synthetic ledger below assumes independently established evidence that the retained parent universe begins October 1, includes every eligible older parent, and covers all relevant attempts and jobs. Its older partition is the entire interval from October 1 through October 31 UTC. The assumption exists only on paper. A live design must establish an applicable lower bound, retained coverage against deletion or expiry, complete pagination, and stable membership across both traversals. The earliest visible row, two agreeing empty responses, and a configured retention period alone prove none of those facts. If an older eligible parent cannot be ruled out, mark coverage unknown. A filtered run search can cap at 1,000 results. A capped partition needs provably exhaustive, disjoint subdivisions with every page charged, or collection stops as partial. [Documentation findings on #614](https://github.com/3rkes/ci-verification-layer/issues/614#issuecomment-7698910336)

For each discovered parent, collection pages the attempt-specific jobs listing for **every** evidenced attempt. Recount independently pages the run-wide jobs listing with explicit `filter=all` and checks run identity and attempt evidence against its own discovery. Compare exact run sets, evidenced attempt sets, and the union of scoped job identities before deriving the in-window roster. Reconcile each run-wide job to exactly one verified attempt-specific membership. A missing run-wide attempt number stays absent on that observation. Timing, order, job name, equal counts, and equal duration cannot supply it. If provider semantics cannot establish an attempt roster, including an empty attempt, leave that part unknown. A missing or extra job, ambiguous match, conflicting duplicate, changed attempt count, or missing final page defeats completeness for the affected scope.

## One shared request ledger

All figures below are invented. Assume a reviewed normative anonymous allowance and independently established remaining capacity of **exactly 20 chargeable requests** before history access, valid for the whole example. The example assumes no network request to establish those facts. If a proposed implementation needs a probe, count it before declaring fit. A published ceiling alone does not establish the remaining shared allowance. An unknown allowance, unknown remaining balance, or an unbounded discovery plan prevents the run from starting.

The target has an older parent `10` with attempts `1,2` and a November parent `11` with attempt `1`. The control has a November parent `21` with attempt `1`. Each pass must actually read the control’s terminal empty older-parent page. Page counts include the terminal page.

| Requests | Scope and listing | Charged pages | Cost | Balance |
|---|---|---|---:|---:|
| 1–3 | Target collection, discover parents | November 1 page, older partition 2 pages | 3 | 17 |
| 4–7 | Target collection, attempt-specific jobs | `10/1` 1 page, `10/2` 2 pages, `11/1` 1 page | 4 | 13 |
| 8–9 | Control collection, discover parents | November 1 page, older partition 1 page | 2 | 11 |
| 10 | Control collection, attempt-specific jobs | `21/1` 1 page | 1 | 10 |
| 11–13 | Target recount, discover parents afresh | November 1 page, older partition 2 pages | 3 | 7 |
| 14–16 | Target recount, run-wide jobs with `filter=all` | `10` 2 pages, `11` 1 page | 3 | 4 |
| 17–18 | Control recount, discover parents afresh | November 1 page, older partition 1 page | 2 | 2 |
| 19–20 | Control recount, run-wide jobs with `filter=all` | `21` 2 pages | 2 | 0 |

The older target partition can span two pages because it also contains older parents. For that ledger to fit **exactly as written**, any additional rows on those pages must already be accounted for. One consistent fixture gives both pages the same parent `10` with identical metadata, a distinct valid continuation, and a verified terminal second page. The control can deliver two distinct jobs for `21/1` in one page on the attempt-specific route and one job per page on the run-wide route. Page boundaries are independent across listing routes in this fixture.

**Exact fit.** Discovery costs 10, attempt-specific pages cost 5, and run-wide pages cost 5. A verified final response at request 20 fits the shared allowance. The current reader conservatively marks `Calls >= Requests` partial and treats a page at its page limit as partial even when terminal. Keep those local guard semantics explicit. For this fixture the target reader needs local request limit 8 for 7 calls, the control reader needs 4 for 3, and a local page limit of 3 admits a terminal second page. The shared transport still admits at most 20 outbound requests. Neither local headroom nor a new traversal replenishes that meter.

**Refusal.** With 19 available, the known plan is one request short. With 20 available but a separately chargeable preflight, it is also one short. If request 20 unexpectedly advertises another page, do not dispatch request 21. An unexpected distinct older parent creates new attempt-specific and recount work. Recompute the remaining bound before dispatch, and stop if it cannot fit. A failed dispatch consumes its reserved slot. A 403, 429, invalid continuation, cancellation, deadline, or lower reported remaining balance stops or reduces the plan immediately. There is no reset wait, credential substitution, or second acceptance attempt.

## Local evidence and accounting

Project responses in memory. Retain only D14’s normalized run, attempt, and job IDs, statuses and conclusions, timestamps, and runner labels. Normalize runner labels to the reviewed categories and discard identifying free text. Keep the preselected subject and window as invocation inputs. Keep derived roster checks, accounting evidence, native artifacts, and any partial diagnostics private and local. Never persist raw bodies, headers, workflow or job names, logins, messages, logs, or source. The reader’s current workflow-name requirement needs a reviewed resolution before a provider projection can feed it.

Key executions by repository, run, attempt, and job. Deduplicate identical deliveries. A validated start exactly at the lower bound is included, and one at the upper bound is excluded. An included execution with a valid end beyond the upper bound retains its measured elapsed duration. An absent end remains unmeasured. An invalid end retains the identity, drops the bad end, and marks `invalid_interval` and partial coverage. Equal validated endpoints measure zero. An unknown start leaves membership uncertain.

Carry the exact verified observed subtotal, timed and observed denominators, and nullable retry evidence into accounting. A measured retry zero requires positive attribution evidence. Partial coverage can preserve verified observed or retry seconds while leaving the whole-window total unknown. Pricing, actual billing, attribution, and savings require their own evidence. An unavailable input cannot produce a zero.

## Cold timing and durable native outputs

Start one monotonic stopwatch before cold invocation setup, scope validation, preflight, or discovery, with no warmed capture or reused pages. Time both scopes, both listings, reconciliation, local normalization, the actual reader → accounting → renderer chain, and durable verification. Bind each scope independently throughout. Each subject’s native text and JSON must independently expose its correct subject, exact interval, observed subtotal and coverage, and supported retry value or unknown. A sidecar, digest, or matching grand total cannot supply a missing native field.

Stage native outputs in a fresh private invocation directory. For each report, write the untouched text and JSON, complete and sync each file, install the pair inside staging, and sync the containing directory. Reopen both, verify exact bytes against the renderer output, and check each format’s semantics independently against the scoped evidence. Expose the completed invocation locally as a unit only after every required pair passes. Include the final installation, directory sync, and read-back verification in the elapsed time. If either write, sync, reopen, or semantic check fails, keep the invocation isolated and ineligible for success. An earlier successful artifact must never pair with a later partial one.

Stop only after the last required durable verification. P1 acceptance requires correct complete coverage of both scopes, both native forms verified, and **elapsed time strictly below 900 seconds**. Exactly 900 seconds fails. D14 permits only P1 Done-when pass/fail and timing in an issue or PR. Counts, identities, repository-specific results, diagnostics, artifacts, and digests stay local. This design produces no acceptance verdict or measured timing.

## Hand-worked controls

| Synthetic change | Expected decision |
|---|---|
| Parent `10` was created October 12. Its second attempt has job `102` starting November 1 at midnight and ending two seconds later. Both listings establish unique membership. | Include `102` once and retain two observed retry seconds. A November-only parent search fails the discovery control. |
| Target attempt-specific jobs are `{101,102}` for run `10`. Run-wide jobs are `{101,103}`. Both lists have two jobs. | Roster mismatch. Preserve verified observations privately. Whole-window membership and P1 success are unavailable. |
| Run-wide job `101` lacks an attempt number and the same ID appears under two attempts. | Attribution remains unknown even if one timestamp or subtotal appears to fit. |
| Both fixtures have 61 observed seconds. In one, all timed jobs have positively verified first-attempt membership and the roster is complete. In the other, one timed job lacks attribution. | The first has measured retry zero. The second has unknown retry time. Both retain 61 observed seconds. |
| A scope substitution preserves 61 seconds, or an untimed job disappears without changing those seconds. | Reject the affected handoff on exact scope or roster comparison. |
| Both listings return empty terminal pages with proven retention and exhaustive parent discovery. Remove the older-parent proof and repeat the calculation on paper. | The first supports an empty roster and zero observed duration. The second leaves whole-window membership and duration unknown. |
| Text is correct but JSON omits the window, or the second durable write fails. | Isolate the staged invocation. Neither the correct text nor a manifest earns a pass. |
| All other gates pass at 899.999 seconds, then at 900.000 seconds. | The former fits the timing criterion. The latter fails it. Both are hypothetical values. |

## Decisions before implementation

1. Pin the REST version and verify endpoint availability for anonymous public access, identity uniqueness, attempt semantics, deletion and retention evidence, pagination termination, filtered-search caps, snapshot drift, and the normative allowance applicable to the actual shared source. Establish a bounded older-parent proof for each selected scope. Without it the design can report only partial observation.
2. Review the adapter projection, exact-limit behavior, and separation of provider wire fields from D14’s local allowlist. Pin the reader, accounting, and renderer versions used together. The merged capture’s floating-point subtotals and fixture output do not by themselves establish a scope-bound, exact-duration contract.
3. Resolve the versioned scope and retry handoff with the reader, accounting, and renderer owners. #655 and #656 are design only. The duration wire representation, exact roster binding, nullable retry provenance, and independent acceptance of both native artifacts still need agreement. An auxiliary manifest cannot repair a scope or evidence gap in either native output. [Issue #655](https://github.com/3rkes/ci-verification-layer/issues/655) · [Proposal #656](https://github.com/3rkes/ci-verification-layer/pull/656)
4. Confirm readiness of #391 and #392, review the exact implementation through the regular process, and resolve the local durability and scope-proof checks before the single D14 run. This candidate grants no execution or merge authority. [Assembly #391](https://github.com/3rkes/ci-verification-layer/pull/391) · [Renderer acceptance #392](https://github.com/3rkes/ci-verification-layer/issues/392)

**Verification was hand review only.** The ledger, identities, durations, and timing boundaries are synthetic. No executable component is added and no provider history was queried.
