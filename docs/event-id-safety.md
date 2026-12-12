# Exact test identity at the customer CI boundary

Proposed for #80 after the #39 pytest privacy review at `6d0a36f`. This profile uses the existing [v1 contracts](../api/README.md). The service needs an exact identity for each collected case. Only the local runner adapter needs the selector that executes it.

## Assign once, resolve locally

For this pytest profile, a trusted, customer-controlled catalog assigns each logical case a permanent literal alias such as `case-0001`. Allocate the digits independently of paths, names, parameter values and discovery order. Keep the assignment stable across retries and rediscovery. Retire an alias when its case is removed and never reuse it for a different case. The profile permits only catalog entries matching the entire ASCII pattern `case-[0-9]{4}`. A matching string supplied by a test or found in a node ID has no authority. Exhaustion requires fallback. Other runners and dynamically generated cases without trusted assignments require their own verified binding before adoption.

Inside customer CI, trusted discovery binds each catalog entry to exactly one collected item using its registered case identity, including the particular parameter case. Verify the complete inventory before sending a request. Freeze a two-way lookup for (repo, head_sha, runner, inventory_id). Keep raw selectors in job-local memory, discard the map at job end, and rebuild and verify it locally if another job needs it. A different snapshot requires a fresh decision. Selection and reporting both consume this binding:

| Customer CI operation | Value used |
| --- | --- |
| Discover an item or observe its result | Look up its exact collected identity and selector in the frozen map. Export the registered alias byte for byte. |
| Receive a typed selected ID | Check runner kind and membership, resolve the alias to its one local selector, and pass an exact literal runner argument. Reject option-like or ambiguous selectors and shell evaluation. |
| Compare a full run | Match the same alias under the decision's scope. The service never receives the reverse lookup. |

Raw parameter strings, node IDs containing them, and the map stay out of verification artifacts, logs, diagnostics, coverage fields, skip reasons and network payloads. Length limits and character checks cannot establish provenance. Do not try to reconstruct identity by stripping brackets, redacting substrings, hashing a raw value, normalizing names or numbering duplicates by arrival. Two variants of one function can have different outcomes.

## Walk one synthetic case through v1

Use the existing [request](../api/examples/request.json), [subset decision](../api/examples/selection.json), [event](../api/examples/event.json) and [pending miss](../api/examples/miss-pending.json). Keep their envelope fields. In this fixture, discovery registers the cart case as `case-0001` and the login case as `case-0002`. The latter resolves locally to `tests/test_user.py::test_login[SYNTHETIC_PRIVATE_ARG]`. The marker stands for a value that must stay in customer CI.

1. In `inventory-7`, send exactly `["case-0001","case-0002"]`. Bind the response to repo, base and head SHAs, runner and inventory ID. In `decision-7`, select `{"kind":"pytest_nodeid","test_id":"case-0001"}` and persist the existing skipped rule against `case-0002`. Verify a disjoint, exhaustive partition and a nonempty selection. Resolve the selected alias locally before accepting it.
2. Shadow executes the normal full suite. Independent CI metadata binds (example/widgets, run-11, attempt-1) to decision-7, PR 17, its head and pytest. The reporter maps the failed login item to `test_id: case-0002` and emits `test_attempt: 1`. Omit coverage when unmeasured. Use an empty array only for measured zero paths.
3. Join that failed event to the stored skip by exact alias and trusted scope. Record the pending miss immediately, copying the event identity and observation time, with flaky classification unknown. Its occurrence key is (decision_id, repo, head_sha, runner, run_id, run_attempt_id, test_id, test_attempt). A duplicate delivery counts once. A passing attempt 2 retains the first miss. A failed or errored attempt 3 adds a second miss. A CI rerun has a distinct run_attempt_id and requires its own trusted binding. Attribution and flaky classification updates preserve each occurrence. These misses affect one PR.

## Fallback and incomplete evidence

Before selection, a missing entry, duplicate alias or selector, stale map, unsafe identity, incomplete inventory or inability to reproduce an exact binding requires the normal full suite. Never send a partial inventory to obtain a subset. Apply the same fallback to an unknown response ID, invalid partition, low confidence or expiry of the overall three-second budget. For a bound v1 response the existing [full-suite example](../api/examples/full-suite.json) carries empty selected and skipped arrays and the missing-evidence reason. A local discovery failure needs no request.

After execution, omit an unsafe or unmapped observation before serializing anything. Preserve the runner's native result and exit status. Reconcile the expected full-run inventory and attempt/completion evidence with the safe observations. An unresolved omission, conflicting duplicate, unknown retry identity or untrusted decision/PR/run link makes the comparison incomplete. Keep independently confirmed misses and the original observation on conflict. Withhold a total miss rate, zero-miss claim and coverage claims for missing evidence. A complete list of safe events alone cannot prove that all attempts were reported.

## Acceptance before adoption

With team-owned fixtures, inspect every verification-owned output for the synthetic marker and raw selector. Exercise both mapping directions, duplicate registrations and missing entries, independent run bindings, repeated deliveries and distinct attempts. Compare native pytest outcomes and exit codes with and without reporting on the same failing fixture. Schema and modeled consumer checks cover wire shapes, joins and fallback. Runner binding, artifact containment, completeness signaling across jobs and exit parity require adapter and consumer verification before enabling this profile.
