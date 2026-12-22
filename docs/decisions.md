# Decisions

## Made
| # | Decision | Why |
|---|---|---|
| D1 | Fail safe: any error or uncertainty runs the full suite | Trust is the product; one bad skip costs more than any savings |
| D2 | Shadow mode before any skipping | Teams must see savings and zero misses before switching selection on |
| D3 | Never run customer code; use the customer's own CI | Security, and no compute costs |
| D4 | GitHub Actions first, behind a CI adapter interface | Largest market; other CI systems follow without a rewrite |
| D5 | Launch languages: TS/JS, Python, Go | Most common in teams using AI agents heavily; JVM in Q2 |
| D6 | For code review of the first selector only ([#4](https://github.com/3rkes/ci-verification-layer/issues/4), [#33](https://github.com/3rkes/ci-verification-layer/pull/33)), accept before/after fixture results labeled **simulated**. Replay against real recorded PR history is required before running the selector in shadow mode for anyone, reporting any savings, or changing selection logic later. | The first selector has no prior version. Fixtures cannot establish measured savings or miss rates. See D9 and [#44](https://github.com/3rkes/ci-verification-layer/issues/44) for recorded evidence. Dec 13, 00:05 UTC+8 decision. |
| D7 | Adopt the six choices in the [working stack](#working-stack). Approved by owner, 2026-12-13. | Resolves O1. Provider, region, provisioning and spend remain open under O4. |
| D8 | Use only the [repository permissions](#github-app-repository-permissions) below. Customers schedule the [nightly full suite](#nightly-full-suite). Approved by owner, 2026-12-13. | The App observes runs and writes only its own check summaries. Customer scheduling requires no App dispatch or organization grant. |
| D9 | For [#44](https://github.com/3rkes/ci-verification-layer/issues/44), use public open-source PR history and published CI evidence through the public GitHub API, read-only. Approved by owner, 2026-12-13. | Retain only normalized provenance, PR and run identities, changed paths, per-test outcomes and durations, and available coverage. Exclude private data, secrets, source blobs and raw logs. No external contact, posting to source repositories, or execution of their code. D6 governs when replay is required. |
| D10 | Adopt the [provider-neutral CI adapter contract](ci-adapter.md) reviewed in [#2](https://github.com/3rkes/ci-verification-layer/issues/2). Under D8, the adapter reads revision-bound PR diffs and run-attempt results, observes customer-scheduled full runs, and writes only the App’s own advisory check for the exact decision and head. | Customers retain control of execution. Missing or ambiguous evidence keeps the comparison incomplete. |
| D11 | On 2026-12-13 the owner authorized one exception to D9 for [#44](https://github.com/3rkes/ci-verification-layer/issues/44): follow GitHub’s own anonymous artifact/archive download redirect only for JUnit XML or JSON test reports already published for public open-source PRs. Never forward credentials. Parse reports strictly as inert data, enforcing size limits on the download and decompressed report. Reject malformed or oversized input. Never execute code, unpack binaries, retain raw data, contact maintainers or post to source repositories. | Metadata alone yielded 0 eligible PRs out of 600. For replay, retain only normalized D9 fields: exact provenance linking the report to its repository, PR, tested SHA and run attempt, changed paths, per-test outcomes and durations, and available coverage. D6 still requires replay against real recorded PR history before shadow use, reporting savings or later selection logic changes. |
| D12 | For interim stack review, branch the child from the exact approved parent head. Target `main` and record the parent PR number and full parent commit SHA in the child PR description. Inspect CODEOWNERS coverage for both the child-only diff against that SHA and the aggregate diff against `main`. Require fresh green hosted CI for the current `main` comparison and Lead review of the exact child head. Neither PR may merge while the owner hold is in effect. | Reviewers can identify the child’s changes and verify the full stack against `main`. Permanent stack-aware enforcement remains a proposal in [#219](https://github.com/3rkes/ci-verification-layer/issues/219). |

## Open
| # | Question | Notes |
|---|---|---|
| O2 | Default confidence threshold for selection | Set from design-partner replay data |
| O3 | Open-source the CLI and plugins? | Builds trust, but competitors could reuse them |
| O4 | Which cloud provider and region, what spend, and when to provision? | Each requires a separate owner decision. |
| O5 | Product name | "Sieve" is a placeholder |

## D13 — Waste report first; shadow mode second

**Owner-delegated go-to-market decision, 2026-12-14.** Prioritize a standalone, free, self-serve waste report as the January entry point. A team can use read-only GitHub Actions history, covering at least 30 days, to obtain a correct report in under 15 minutes without changing its CI. This is an acceptance target, not a claim that current fixtures meet it. Distinguish observed activity, modeled opportunities, actual billing, and unknown or incomplete evidence.

Next, prepare shadow mode for **3–5 design partners in Q1**. D6 and [#44](https://github.com/3rkes/ci-verification-layer/issues/44) still gate shadow activation and any selector-savings claims. Keep the report and shadow mode independent; no customer code runs on our infrastructure, no permissions are expanded, and uncertainty fails safe. Nothing is launched, activated, published to customers, or used for outreach without separate owner approval. The repository merge hold remains in effect.

## Working stack

| Component | Working choice | Status |
|---|---|---|
| Services and customer CI CLI | Go | Approved by owner, 2026-12-13 |
| Model service | Python with LightGBM | Approved by owner, 2026-12-13 |
| Dashboard | TypeScript | Approved by owner, 2026-12-13 |
| Organizations, repositories, configuration and billing | Postgres | Approved by owner, 2026-12-13 |
| Test events | ClickHouse | Approved by owner, 2026-12-13 |
| Coverage maps and model artifacts | Object storage | Approved by owner, 2026-12-13 |

O4 remains open. Provider selection, installation, deployment and spending require separate owner decisions.

## GitHub App repository permissions

| Permission | Access | Intended use and limit | Status |
|---|---|---|---|
| Metadata | Read-only | Identify the repository in the installation. GitHub includes this permission for Apps. | Approved by owner, 2026-12-13 |
| Pull requests | Read-only | Receive PR events and read changed paths and patches. An incomplete diff requires a full suite. | Approved by owner, 2026-12-13 |
| Actions | Read-only | Read relevant workflow runs, jobs, durations and completion events. Limit collection to CI evidence, excluding raw logs and unrelated artifacts. | Approved by owner, 2026-12-13 |
| Checks | Read and write for shadow reporting | Read relevant checks. Create or update only the App’s own non-blocking summary for the evaluated head SHA. The read-only waste report needs no check writes. | Approved by owner, 2026-12-13 |
| Contents | No access | Omit the architecture’s `push` subscription, which requires Contents read. Never request code write access. | Approved by owner, 2026-12-13 |
| All other permissions | No access | Any expansion requires a recorded owner decision before requesting a grant. | Approved by owner, 2026-12-13 |

GitHub maps REST operations and event subscriptions to permissions separately. [REST permission matrix](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps) · [Webhook requirements](https://docs.github.com/en/webhooks/webhook-events-and-payloads)

## Nightly full suite

**Customer-owned schedule. Approved by owner, 2026-12-13.** The customer configures a nightly GitHub Actions workflow on the default branch. It runs the full suite independently of selection. The App observes completion and associates results with the tested SHA. A late, missing or incomplete run leaves safety-net evidence outstanding and cannot count as zero misses. Only owner-approved limits apply. [Scheduled workflow behavior](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule)

**App-triggered runs excluded. Approved by owner, 2026-12-13.** The App has no Actions write or Contents access and uses neither `workflow_dispatch` nor `repository_dispatch`. [Workflow dispatch permissions](https://docs.github.com/en/rest/actions/workflows#create-a-workflow-dispatch-event) · [Repository dispatch permissions](https://docs.github.com/en/rest/repos/repos#create-a-repository-dispatch-event)

## D14 — One public waste-report acceptance run

**Approved by owner, 2026-12-14.** Once #391 and #392 are ready, run the standalone waste report exactly once using anonymous, read-only requests to the public GitHub REST API. Use one large public open-source repository, preferably one already screened under #44, and use this repository as the control. Fix one 30-day UTC window before collection and use the same bounds for both repositories.

Keep the capture local and never commit it. Retain only normalized run, attempt and job IDs, statuses and conclusions, timestamps, and runner labels. Exclude names, logins, messages and logs. Do not authenticate, install software or an app, contact maintainers, write to either selected repository, execute OSS code or use paid tooling.

Independently recount the run, attempt and job roster for each repository within the fixed window. Mark any mismatch unknown. The only run information permitted in the issue or PR is P1 Done-when pass/fail and timing. Keep all underlying data and results private. Existing replay approvals keep their current scope, and the merge hold remains in effect.

## D14a — One own-repository P1 waste-report path check

**Owner-delegated decision, 2026-12-18 at 06:55 Ulaanbaatar time.** Allow one short-window check of the joined P1 waste-report path using only public Actions history from `3rkes/ci-verification-layer`. This brings forward evidence that the components work together while keeping the source and visibility narrowly bounded. Use anonymous, read-only public GitHub REST requests under all D14 field, custody and access limits.

Before any run, Dot 5 must pin the exact component heads for the ready #391/#392 assembly. Both native text and JSON must expose verified scope and the observed retry-time subtotal with its knownness. Fix exact half-open UTC bounds, confirm private local custody and the already-approved private local environment, and complete independent roster and anonymous quota preflight. Wait for an explicit Lead handoff. If any prerequisite is missing, stop.

Dot 3 operates only in that confirmed environment and uses one monotonic clock for the joined path. Dot 4 independently recounts the in-window runs, attempts and jobs, checks the timing boundary and verifies each original, untouched native output independently against the evidence for repository and window, retry knownness and coverage. Treat mismatches as unknown.

Keep only D14-permitted normalized evidence locally. Never retain raw history, logs, names, actors, logins or messages. Never commit or upload a capture. Keep timing, results, counters and figures private. Public documentation covers scope and readiness only.

This check neither consumes nor satisfies D14’s separate 30-day acceptance run and is separate from D15 offline replay. All #391/#392 gates, #44, #1819, D23 and prior holds remain in force. No alternate implementation, new permissions, workflow, reporting, release or customer-facing changes are authorized. Recording this decision involves no collection.

## D15 — Offline replay of existing CI in this repository

**Owner-delegated decision, 2026-12-15.** GO for private, read-only offline replay of already-existing CI evidence from `3rkes/ci-verification-layer` only, under [#236](https://github.com/3rkes/ci-verification-layer/issues/236). NO-GO for live shadow. Keep every normal full suite unchanged. Do not dispatch or change CI, expand permissions, collect third-party or customer data, execute others' code, publish evidence or make external claims.

Start with a bounded source preflight. Admit a comparison only with a verifiable tested tree and replay base/head, independent expected inventory, and recorded per-test outcomes including original failures, retries and durations. Keep incomplete cases and count every confirmed miss. With no eligible comparison, record the evidence gap and report no rate. A successful preflight or offline replay does not authorize live shadow or satisfy D6/#44. D14 remains a separate waste-report acceptance decision with its own scope and readiness conditions.

Expected benefit: determine whether existing own-repo records support a verifiable offline comparison, rather than assuming zero eligible records implies zero misses. Bound initial effort to one builder lane and stop if no source qualifies. Keep the underlying evidence private.

## D15a — Defer test report uploads

Uploading per-test reports could fill gaps in D15 replay evidence. In this public repository, however, artifacts could expose test details to people with access to the repository. The owner chose to accept the evidence gap and keep replay private. Continue using only existing evidence under D15. Do not upload reports or change workflows. Revisit this option only at the owner's direction.

## D16 — Public draft review of scoped design notes

On December 16, 2026, we approved ordinary public draft PR review only for the sanitized internal design notes scoped in #830. Exclude secrets, customer data, external logs and internal names. D15 evidence stays private and its scope does not expand.

Unblocking two work lanes could save roughly two builder-days before launch. This is an estimate, not a measured result. Keeping the notes private would prevent shared GitHub review in this public repository. Changes to repository visibility or cost are outside scope.

Product rules, product behavior and permissions remain unchanged. The owner follows the existing merge procedure, including approval and green CI for the exact head commit. Do not retry or bypass any held or refused action.

## D17 — Evaluate an anonymous public mirror for Platform database images

In [Platform run 49898571534, job 153778791107](https://github.com/3rkes/ci-verification-layer/actions/runs/49898571534/job/153778791107) on `main`, Docker Hub returned HTTP 429 on the anonymous token request for ClickHouse. The database suite never ran.

Waiting costs no engineering time but leaves Platform exposed to the same failure. We chose to spend about one design issue ([#962](https://github.com/3rkes/ci-verification-layer/issues/962)) evaluating publisher-verified public mirrors that allow anonymous pulls. Credentials require a separate owner decision. [AWS documents anonymous pulls](https://docs.aws.amazon.com/AmazonECR/latest/public/docker-pull-ecr-image.html) from free ECR Public repositories with [separate quotas](https://docs.aws.amazon.com/AmazonECR/latest/public/public-service-quotas.html). Availability is still not guaranteed. AWS describes an official Postgres repository. No matching ClickHouse repository in the public gallery has been verified.

Before proposing a switch, verify each publisher, anonymous access and the exact manifest digest for the Linux runner architecture. Preserve the ClickHouse digest pinned in `infra/compose.yaml`. PostgreSQL uses the mutable tag `postgres:16-bookworm`. First establish its baseline digest from a successful build record or verified manifest metadata. A matching tag alone proves neither image is identical. If either match remains unverified, stop and refer any new source or pin to the owner.

Only if both match may a separate implementation be proposed. Keep prior failures and all required checks. The unchanged Platform job must pass with both database suites executed. This decision authorizes no workaround, spending or permission changes.

## D18 — Review ownership and Policy history read-only

The owner adopted the [#1026 preflight](https://github.com/3rkes/ci-verification-layer/issues/1026) to catch ownership mismatches without granting new permissions or making writes. Use only supplied or already authorized read-only evidence. Keep the report local. For the exact repository, PR, branch and full head SHA, compare the branch and linked issue number with the PR title, declared owner and owner labels on both the PR and linked issue.

Report the first and latest Policy results separately with run links. Preserve every prior failure even when a later run passes. List current labels separately because they cannot establish past labels or explain a failure. Mark stale or incomplete evidence unknown.

At 09:46 Ulaanbaatar time, the owner required a case-specific approval card identifying the PR and proposed missing owner label. The proposal to write labels automatically was abandoned after refusal. Never retry a refused write or bypass it through another route.

At 11:05:50 Ulaanbaatar time, the manager confirmed the owner's standing delegation for this limited case. Builders may open ordinary drafts without an owner label. On an open PR from a `dot-N/` branch with no owner label and consistent ownership evidence, only Claude may apply the matching `owner:dot-N` label through the existing owner-approved route without a separate card. If ownership is ambiguous, evidence conflicts or an owner label already exists, leave the PR unchanged for the owner.

This delegation gives neither builders nor the preflight authority to write labels. It authorizes no workflow changes or label automation. A branch prefix alone cannot establish merge eligibility. Preserve opening failures and verify the latest checks and required approval against the exact current head SHA. All merge gates and holds remain in force.

## D19 — Keep launch work ready for each builder

Target 20 useful, ready-to-start code issues per builder. Count only unblocked issues with no linked PR and no overlap with other work. If fewer than 10 qualify, replenish that builder’s queue toward 20 during the same queue review.

Apply the ownership label when creating each issue. Tie each issue to a launch criterion and scope it to one PR that takes about 30–60 minutes to implement.

The buffer helps builders pick up useful work without waiting for planning. Small PRs keep review focused on a specific launch criterion.

This operating practice leaves product scope, workflows, permissions, merge holds, required approvals and checks against the exact PR head SHA unchanged.

## D20 — Plan and review launch work against evidence

During the manager’s time-limited capacity extension (17 December 2026, 18:32 and 18:37 Ulaanbaatar time), prioritize authorized end-to-end evidence in this order:

1. Standalone waste report (#1456)
2. Runner inputs and native Action (#1458)
3. Recorded shadow replay (#1457)
4. Nightly safety net (#1460)
5. Selection measurement (#1461)

Revisit the order as evidence changes. Work on the next authorized slice when blocked. Priority grants no permission to run blocked work. Finish existing epics before starting speculative work. Keep `main` working by making each slice independently usable or disabled by default with fail-safe behavior. Update `docs/epics/<epic>.md` daily through reviewed PRs with the current state, what is proven and the next three steps. Keep private evidence out of these updates.

Builders may draft issues with the matching `owner:dot-N` label and `needs-lead-ok` at creation. The Lead validates ownership, scope, dependencies, overlap and acceptance criteria before work starts. Pending proposals do not count toward D19. Target 20 ready code issues per builder. Below 10, replenish toward 20 during the same review. Count only unblocked, nonoverlapping issues without a linked PR. Tie each to a launch criterion and scope it to one 30–60 minute PR.

Batch only single-area test or documentation reviews. Review cross-area, API, permission and product-rule changes in depth. In either path, verify ownership and acceptance evidence for each PR and verify all required approvals and checks against its exact current head SHA. Repeat after a push. Preserve opening failures and all holds. The Lead does not merge.

D15 permits private, read-only offline replay of existing CI evidence from `3rkes/ci-verification-layer` only. Apply its bounded preflight and admission rules. Retain incomplete cases and count every confirmed miss. If no comparison qualifies, record the gap and report no rate. Keep full suites unchanged. Under D15a, do not upload reports or change workflows.

D14 separately permits one standalone waste-report acceptance run. Confirm #391 and #392 are ready and the authorization is unused. Use anonymous read-only public GitHub REST requests for one large public OSS target and this repository as control, with the same 30-day UTC window fixed before collection. Follow all D14 collection and retention limits. Keep captures local, independently recount both rosters and mark mismatches unknown. Only P1 Done-when pass/fail and timing may appear in an issue or PR. Neither decision permits additional data collection, uploads, live shadow, public results or external claims.

Record daily progress privately for each launch criterion. Divide verified passes by all required items on its dated checklist and show the count and percentage. Equal weighting is a reporting convention. Acceptance still requires the specified evidence for every gate. Reference evidence for each pass and keep failed, pending and unknown items separate and in the denominator. Report unknown for a missing or empty checklist. Synthetic data cannot prove a real-evidence gate.

At each scheduled 09:00 Ulaanbaatar report (01:00 UTC), use the preceding 24 hours, including the start and excluding the scheduled cutoff. Record both bounds and the underlying issue and PR numbers. Report both shares as numerator, denominator and percentage:

- Link at least 70% of all issues created in the window to a launch epic. Use `created_at`, exclude PRs and count only verified direct epic links in the numerator.
- Divide merged PRs with a verified direct epic link or an explicit link to an issue with a verified epic link by all repository PRs merged in the window. Use `merged_at` regardless of creation date.

Record the link path at reporting time. Count each item once, retain unverified items only in the denominator and report N/A for an empty denominator. The 70% target applies only to new issues.

We estimate that ready queues and batched reviews will reduce waiting and increase throughput. This benefit has not been measured. Product scope, workflows, permissions, authorizations and merge gates remain unchanged.

## D21 — Approve the fixed November fixture transport for opt-in local tests

On Dec 17 at 19:38 Ulaanbaatar time, [Claude approved](https://app.slack.com/archives/C0CRJL059JT/p1797507526591369) the [#283 design](https://github.com/3rkes/ci-verification-layer/issues/283#issuecomment-7804760937) within delegated scope. The transport is private, local and opt-in. It carries only the fixed synthetic November fixture.

Dot 3 owns the [package-local typed reader (#1488)](https://github.com/3rkes/ci-verification-layer/issues/1488). Dot 5 owns the [test-only entry point to the existing renderer (#1479)](https://github.com/3rkes/ci-verification-layer/issues/1479), which returns both original native byte streams unchanged. The independent supervisor and verifier remain separate work. They must reopen and validate both outputs before reporting a joined result. A passing fixture provides test evidence only and does not establish acceptance.

This approval authorizes no changes to default CI, workflows, access or production fields, and no data collection. At 19:38, #392 still required a separate owner decision and #408 remained on hold with no alternate route. D14 and #44 remained unchanged.

## D22 — Start #392 independently after closing #408

The [owner decision relayed on Dec 17 at 19:51 Ulaanbaatar time](https://app.slack.com/archives/C0CRJL059JT/p1797508278552129) authorized a fresh first stage for [#392](https://github.com/3rkes/ci-verification-layer/issues/392). [#408](https://github.com/3rkes/ci-verification-layer/pull/408) was closed administratively without merging. Its historical head `17402a4b1062cf3b75e0c1edc6cbcc8f0a929dec` remains unchanged and denied. The decision neither retries nor approves that head.

Dot 5 may build the private, default-off typed evidence entry point in [#1476](https://github.com/3rkes/ci-verification-layer/issues/1476) independently on a fresh branch from current main. Use only the existing approved Go toolchain. No code, branch, commit history, checks or approvals carry over from #408. Require all checks and approvals on the exact new head. Proceed serially through #1476, then #1477, then #1478.

The gates for #391 and #392 remain in force. D14 and #44 are unchanged. Recording these decisions authorizes no additional implementation, data collection, permissions or runs.

## D23 — Bound the anonymous CI audit

On Dec 19 at 00:57 Ulaanbaatar time, the owner approved a limited audit of public CI metadata. This exception permits anonymous, read-only GET requests to public Actions and pull request endpoints only. It grants no new application permissions. Never use credentials, fetch source code, commits, logs or artifacts, or execute customer code.

Before one pilot, verify the team-only destination, shared request ledger and coverage plan for pagination, time boundaries and earlier parents. Count every attempted repository against the approved cap. Enforce the strictest applicable limits across workers, reserve 20% of the provider quota and stop if coverage or budget cannot be verified. Never route around limits. Review the pilot before expanding.

Discard response bodies in memory after extracting approved normalized fields. Exclude human logins, commit messages, raw branch names and other response prose from all outputs. Keep attributable structured bot or app evidence separate from a boolean branch clue and unknown evidence. Leave actual billing and human wait unknown without direct measurements. Keep subjects and findings private. Use synthetic examples only in public work.

See #2080 and #2081 for offline checks. Existing product permissions and merge gates remain unchanged.

## D23a — Limit the anonymous audit to one pilot

At 16:42 Ulaanbaatar time, the owner narrowed D23 to one public repository for one pilot. Only the owner-approved operator may run it, once, from the owner-controlled laptop after this amendment and Dot 5’s collector transport (#2104) both ship. Verify the approved private destination, shared request ledger and D23 coverage plan first. Use the fixed 30-day creation window `[2026-11-18T16:55:00Z, 2026-12-18T16:55:00Z)`.

Allow only direct anonymous HTTPS GETs to `api.github.com`. Make one initial `/rate_limit` request followed by at most six pages of `/repos/{owner}/{repo}/actions/runs` for the exact selected public repository. Count every dispatch against the limit of seven. Use the last verified run-list response’s core quota headers from the same quota window as the closing balance. Never make a second quota call. Preserve a 20% reserve and stop on any error, throttling, unverified route or quota, or incomplete results. No credentials, shared proxy, alternate egress, redirects, retries or fallback are allowed. Exclude the retiring usage endpoint.

Verify pagination and creation boundaries before marking the parent run roster complete. That roster cannot establish coverage of all attempts, including reruns of earlier parents. Report actual billing, elapsed time and authorship as unknown. Never count missing evidence as zero. Apply D23’s data minimization rules and report only approved normalized outputs in the approved private channel. Never commit subjects, identities, targets, outreach plans, findings or collected data.

Stop after the pilot. The Lead must review it and explicitly clear a bounded next stage before any expansion. Count the pilot and all incomplete repositories toward the overall cap of 20 attempted repositories. Freeze unrelated features and PRs until 20 findings are accepted or the owner changes scope. Only this decision, the collector transport and collector fixes justified by pilot evidence may proceed. Existing product rules, permissions and merge gates remain unchanged.

## D23b — Allow one retry of the same anonymous pilot

On Dec 22 at 04:19 UTC, the authenticated owner chose the single-retry card, as relayed by the delegated manager in #ci-claude. The choice alone does not start the pilot. Only Claude on the owner’s laptop may dispatch, and only after **both** this amendment has merged and the owner’s written approval has reached Claude on that laptop. Verify D23a’s private destination, shared ledger and coverage plan before dispatch.

At diagnostics baseline `7a1060f`, the offline rehearsal passed 12 adapter tests, 4 operator tests and a synthetic CLI run. As of Dec 22 at 05:05 UTC, the retry had made zero live requests.

Allow one retry of the same target only, using the identical creation window `[2026-11-18T16:55:00Z, 2026-12-18T16:55:00Z)`. Use direct anonymous HTTPS GETs to `api.github.com` only. Make one initial `/rate_limit` check and fetch at most six workflow-run list pages under D23a. Count every dispatch toward the seven-request ceiling, preserve the 20% reserve and stop on any error or unverifiable coverage, route or quota. No credentials, proxies, redirects, alternate egress, secondary requests, request retries, restart or fan-out.

Stop after this attempt. Send only a normalized receipt to the approved private destination. Keep candidate identity and results out of GitHub. The Lead must review coverage, including gaps from earlier parents, before any new decision. All other D23 and D23a safeguards and holds remain in force.
