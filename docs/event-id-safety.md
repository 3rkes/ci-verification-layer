# Exact test identity at the customer CI boundary

Proposed for #80 after the #39 pytest privacy review at `6d0a36f`. This profile uses the existing [v1 contracts](../api/README.md). The service needs an exact identity for each collected case. Only the local runner adapter needs the selector that executes it.

## Assign once, resolve locally

For the shared producer profile (#38, #39 and #41), a trusted, customer-controlled catalog assigns each logical case a permanent literal alias such as `civ_11111111111111111111111111111111`. Issue the token independently of raw selectors, paths, names, parameter values and discovery order. Never derive it by encoding or hashing any of them. Keep the assignment stable across retries and rediscovery. Retire an alias when its case is removed and never reuse it for a different case. The profile permits only catalog entries matching the entire ASCII pattern `civ_[0-9a-f]{32}`. A matching string supplied by a test or found in a node ID has no authority. Exhaustion requires fallback. Each producer must verify its runner-specific binding. Dynamically generated cases without trusted assignments are unsupported.

Each stage obtains the expected repo, head SHA, runner and inventory_id from the trusted CI job context and its independently registered inventory snapshot. Comparing two fields copied from the map proves nothing. The trusted CI run and attempt identify the job during discovery. Once a decision exists, the coordinator binds that run and attempt to the immutable decision, snapshot and PR. This context stays outside the v1 event payload.

| Stage | Check before using the alias |
| --- | --- |
| Discovery | Compare the actual checkout, runner and complete collection against the expected snapshot and its catalog assignments. Bind each collected item, including each parameter case, to exactly one alias. Freeze the lookup only after an exact match. |
| Selection | Match the request and response to the expected snapshot, including base SHA, and verify the decision belongs to the current run/attempt before applying it. Check the partition and runner kind. Resolve a selected alias to one literal runner argument. Reject option-like or ambiguous selectors and shell evaluation. |
| Reporting | Recheck the snapshot against independent job context. Resolve each observed item back to its registered alias. Bind the run/attempt independently to the expected decision, PR, repo, head and runner before comparing a full run. A CI rerun needs a fresh binding. |

Keep both directions of the lookup in job-local memory accessible only to the trusted adapter components that need them. Discard it at job end. Never serialize it to caches, artifacts, logs or job outputs. A separate process or job must rebuild the binding from trusted local inputs and verify it against the independently registered snapshot. If exact reconstruction fails, use the fallback below.

Raw parameter strings, node IDs containing them, and the map stay out of verification artifacts, logs, diagnostics, coverage fields, skip reasons and network payloads. Length limits and character checks cannot establish provenance. Do not try to reconstruct identity by stripping brackets, redacting substrings, hashing a raw value, normalizing names or numbering duplicates by arrival. Two variants of one function can have different outcomes.

## Walk one synthetic case through v1

Use the existing [request](../api/examples/request.json), [subset decision](../api/examples/selection.json), [event](../api/examples/event.json) and [pending miss](../api/examples/miss-pending.json). Keep their envelope fields. In this fixture, discovery registers the cart case as `civ_11111111111111111111111111111111` and the login case as `civ_22222222222222222222222222222222`. The latter resolves locally to `tests/test_user.py::test_login[SYNTHETIC_PRIVATE_ARG]`. The marker stands for a value that must stay in customer CI.

1. In `inventory-7`, send exactly `["civ_11111111111111111111111111111111","civ_22222222222222222222222222222222"]`. Bind the response to repo, base and head SHAs, runner and inventory ID. In `decision-7`, select `{"kind":"pytest_nodeid","test_id":"civ_11111111111111111111111111111111"}` and persist the existing skipped rule against `civ_22222222222222222222222222222222`. Verify a disjoint, exhaustive partition and a nonempty selection. Resolve the selected alias locally before accepting it.
2. Shadow executes the normal full suite. Independent CI metadata binds (example/widgets, run-11, attempt-1) to decision-7, PR 17, its head and pytest. The reporter maps the failed login item to `test_id: civ_22222222222222222222222222222222` and emits `test_attempt: 1`. Omit coverage when unmeasured. Use an empty array only for measured zero paths.
3. Join that failed event to the stored skip by exact alias and trusted scope. Record the pending miss immediately, copying the event identity and observation time, with flaky classification unknown. Its occurrence key is (decision_id, repo, head_sha, runner, run_id, run_attempt_id, test_id, test_attempt). A duplicate delivery counts once. A passing attempt 2 retains the first miss. A failed or errored attempt 3 adds a second miss. A CI rerun has a distinct run_attempt_id and requires its own trusted binding. Attribution and flaky classification updates preserve each occurrence. These misses affect one PR.

## Fallback and incomplete evidence

Before selection, a missing entry, duplicate alias or selector, stale map, unsafe identity, incomplete inventory or inability to reproduce an exact binding requires the normal full suite. Never send a partial inventory to obtain a subset. Apply the same fallback to an unknown response ID, invalid partition, low confidence or expiry of the overall three-second budget. For a bound v1 response the existing [full-suite example](../api/examples/full-suite.json) carries empty selected and skipped arrays and the missing-evidence reason. A local discovery failure needs no request.

After execution, omit an unsafe or unmapped observation before serializing anything. Preserve the runner's native result and exit status. Reconcile the expected full-run inventory and attempt/completion evidence with the safe observations. An unresolved omission, conflicting duplicate, unknown retry identity or untrusted decision/PR/run link makes the comparison incomplete. Keep independently confirmed misses and the original observation on conflict. Withhold a total miss rate, zero-miss claim and coverage claims for missing evidence. A complete list of safe events alone cannot prove that all attempts were reported.

## Acceptance before adoption

Use the two catalog entries above in team-owned synthetic fixtures. Run these checks before adopting the profile in a producer:

| Fixture change | Expected result |
| --- | --- |
| Select the login alias, then observe its parameterized item | The adapter resolves exactly one item and the reporter returns the identical alias. Inspect all verification-owned outputs for the private marker, raw selector and map. Native runner logs are outside this export boundary. |
| Drop one discovered item, duplicate a selector, or supply a well-formed unregistered alias | Discovery rejects the snapshot before requesting a subset. The normal full suite runs. |
| Supply a stale inventory_id in both the map and response while trusted CI expects inventory-7 | Selection runs the full suite. Reporting marks evidence from the stale snapshot incomplete. Repeat with a mismatched run/attempt-to-decision binding. |
| Confirm the skipped login failure, then withhold an independently expected attempt or its completion evidence | The confirmed occurrence remains recorded. The comparison stays incomplete, with no total or zero-miss claim. Missing coverage remains unmeasured. |
| Run the same retrying fixture with reporting off and on, including reporter fallback | Compare the native exit status, ordered attempts and outcomes for both a terminal failure and a failure followed by a pass. Duplicate event delivery must leave the occurrence count unchanged. |

The v1 contract fixtures model schema validation, event joins and fallback. Runtime binding, output containment, independent completeness evidence and native retry/exit parity require verification by the producer and consumer owners.
