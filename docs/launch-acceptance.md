# Launch acceptance evidence

Use this review matrix for the four [launch surfaces](product.md) on GitHub Actions with Jest, Vitest, pytest and go test. All four await end-to-end evidence. A merged contract or a passing fixture can establish component behavior. Neither establishes a design-partner result.

## Evidence to retain for review

| Class | What a reviewer can verify |
| --- | --- |
| Missing | Identify the expected record, gap and affected count or window. Mark the metric unknown or partial and keep observed failures visible. |
| Synthetic | Hand-check a team-owned fixture against its expected decisions, events and counts. Label all outputs simulated. |
| Recorded | Identify the independent source, capture date, revision, eligible observations and exclusions. Replay can establish how a selector would have behaved on that corpus. Counterfactual minutes remain estimates. |
| Measured | Identify the actual observation, population, period, units, numerator and denominator. Reconcile the calculation to complete, independently bound CI evidence. Assign a class per metric, even within one report. |

Follow [shared API contracts v1](../api/README.md). Bind a decision to the exact request, including repository, PR, base/head, runner and immutable inventory ID. Independently bind the full-suite run ID **and run attempt** to the expected PR, tested SHA, runner and decision. A nearby run, another attempt or a matching branch name cannot supply the missing link.

Deduplicate identical events by (repo, head SHA, runner, run ID, run attempt, test ID, test attempt). Preserve the original on a conflicting delivery and flag the comparison incomplete. A retry is a distinct observation. Count each omitted failed or errored attempt by (decision ID, event identity), including a failure followed by a pass. Report unique affected PRs separately. Retain misses while attribution or flaky classification is pending and through subsequent updates.

## Acceptance matrix

### Waste report

- **Producer and positive check.** The history reader and waste analysis supply the dashboard with at least 30 days of read-only Actions history. Time from connection to correct report must be under 15 minutes with no CI changes. Reconcile total CI minutes to distinct observed job attempts, including reruns, in the stated repo and window. Show cost with rate, units and basis. Show unrelated-test minutes with path/test evidence, agent share with identified and unknown changes, and flaky time with retry evidence. Label projected savings and assumed prices as estimates.
- **Negative check.** With a missing day, unclassified author, missing duration or coverage gap, show the available count and affected denominator beside each partial metric. An empty response cannot establish zero waste. A verified zero requires complete observations. Until history coverage, arithmetic and elapsed delivery time can be reproduced, the report is unverified. Estimates support neither realized savings nor billing.

### Shadow mode

- **Producer and positive check.** The selector records its would-run set before results arrive. Customer CI runs the normal full suite. Shadow accounting joins both and produces the App’s own non-blocking check on the evaluated head, showing selected / inventory tests and every miss occurrence. For the 14-day repo summary, reconcile PRs surveyed, completely compared, and outstanding with reasons. Report distinct affected PRs / distinct compared PRs alongside occurrences, estimated minutes avoided and the evidence behind confidence.
- **Negative check.** Redeliver a failure, then supply a passing retry, a superseded head and a PR lacking its bound full run. Expect one original failure, a separate retry and visibly incomplete comparisons. Keep misses from partial evidence visible separately from the complete-cohort rate. Reconcile late arrivals to the original window. Fixtures, unmatched PRs and repeated attempts cannot supply a 500-PR denominator.

### Selection

- **Producer and positive check.** Review the decision, CLI and runner output against trusted discovery for each launch runner. On a complete, confident request, select all tests covering changed files, recently failed tests and user-designated always-run tests. Check exact literal runner IDs, a nonempty selected set and a complete disjoint inventory partition. Every skipped ID has a stored rule or model score.
- **Negative check.** Change a build config, lockfile or CI file, introduce uncovered code, omit coverage or an always-run ID, or return a stale binding, malformed partition, unencodable ID, low confidence, missing cutoff or API error. Each case must invoke the customer's normal full job with no narrowing arguments. Missing coverage is unmeasured. A measured empty path list proves no covered paths for that observation alone. Start one monotonic 3-second deadline before request preparation, including retries and validation. A logged decision that arrives too late or fails validation must leave the full-suite fallback in effect. Record the actual fallback reason and count.
- **Measured targets.** On design-partner repos compare auditable full-suite baseline minutes with actual selected-job minutes on a comparable basis. Report per-repo minutes, baseline, period, fallback runs and sample sizes for the median percentage saved (target **at least 50%**). Report **fewer than 1 miss per 500 PRs** with raw occurrence counts, affected PRs, eligible distinct PRs and all gaps. Report selection API p95 **under 1 second**, with request population, failures/timeouts and fallback share. Missing baselines, unmatched failures or a synthetic population leave the corresponding target unverified.

### Safety net

- **Producer and positive check.** The customer schedules a configurable nightly full suite on the default branch, independent of selection. The monitor reconciles expected nights against completed full runs on the tested SHA and attempt. For a skipped failure, trace the original decision and introducing change, record the occurrence immediately, then verify attribution, team alert and retraining evidence. Check every miss against the **24-hour detection and attribution** target using change, detection and attribution timestamps.
- **Negative check.** For an expected night with no completion, record overdue coverage at the configured deadline and surface an alert. For a delayed, partial or mismatched run, keep the night outstanding until complete matched evidence arrives. Preserve lateness and any breached deadline on reconciliation. Deduplicate repeated delivery and retain distinct rerun attempts. Report expected, on-time, late, incomplete and missing nights, plus unresolved misses and age. A quiet night without a verified full run cannot certify zero misses or timely attribution.

## Replay gate and access boundary

The first-selector fixture exception in [D6](decisions.md) covers code review of #4 / PR #33 only. Before shadow for anyone or any savings reporting, #44 must qualify recorded public history. Later selection changes also require recorded before/after replay. Survey 2–3 active public open-source repos per launch language and capture at least 500 eligible PRs across all three. Record source, capture date, PR range, redistribution limits, surveyed and eligible counts, and every exclusion. Compare both arms on identical eligible evidence, preserve exact skipped IDs, estimated minutes and miss identities, and fail on any new miss even if totals match. Incomplete comparisons cannot pass.

Use only existing published evidence through the public GitHub API, read-only, within rate limits. Retain normalized provenance, changed paths, exact revisions and run/test attempts, independent per-test outcomes/durations and available coverage. Use a manifest and read-only reproduction instructions where archiving is unsuitable. Exclude private links/data, raw logs, secrets and source blobs. This matrix calls for no collection, third-party execution, external contact, publication or customer CI change.

Approved App access is Metadata, Pull requests and Actions read, and Checks read/write limited to the App’s own non-blocking summaries for writes. The waste report needs no write. Contents, Actions write, organization grants and App dispatch are excluded. Tests and discovery run only in customer CI. This review requires no provisioning or spend.

At drafting, shared contracts (#1 / merged PR #37), miss accounting (PR #34), replay harness (PR #40), CLI fallback (PR #35) and D6 (PR #47) had landed. Recorded qualification #44, integration and fixture issues #51–55 remained open. Owner decisions tracked in #50 were awaiting merge in PR #60. These statuses describe available review inputs. Launch acceptance requires the evidence above.
