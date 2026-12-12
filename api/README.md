# Shared API contracts v1

Run `python3 api/test_contracts.py -v` from the repository root with Python 3 and jsonschema 4.18+ installed. Each schema is standalone JSON Schema Draft 2020-12. Enable date-time format assertions. Examples are synthetic. The tests model consumer behavior without contacting CI.

## Selection

The caller supplies a complete, immutable inventory identified by repo, head SHA, runner and inventory ID. Preserve exact opaque runner IDs. The service binds its immutable decision to the request fields. It checks coverage and import evidence against repo, runner and applicable revision. Missing, incomplete or mismatched evidence requires a full run. Config, lockfile or CI changes and uncovered new or unknown code also require the full suite. Always select changed-file coverage, recently failed tests and user-designated always-run tests.

A subset must partition the entire inventory exactly once. Persist each skipped ID and its typed rule or model score under the decision ID. Confidence and failure probability scores are in [0, 1]. The confidence cutoff comes from repository policy. A missing cutoff requires the full suite. A full-suite result runs the normal full job regardless of the inventory. A narrowed response requires at least one selected ID. If zero IDs are selected, run the normal full suite even when every inventory ID has a skip reason.

Start one monotonic 3000 ms deadline before preparing the request. Bound transport and retries by the remaining time. At expiry stop waiting and run the normal full job. Validate request binding, version, schema, partition, confidence and runner selectors before accepting a subset. On any error or uncertainty, including inability to encode an exact selector locally, run the full suite. The customer's adapter resolves each typed ID against its trusted discovery data and encodes literal arguments for the runner. Never execute a response as a command. This contract carries no provider-specific CI instructions.

## Events and misses

Each event describes one observed test attempt. Its immutable identity is (repo, head_sha, runner, run_id, run_attempt_id, test_id, test_attempt). An in-run retry increments the one-based test_attempt. A retried CI run gets a new run_attempt_id. Deduplicate identical deliveries by this key. Surface conflicting payloads for one key as ingest errors and preserve the original. UTC timestamps end in Z. Duration is elapsed milliseconds. Absent coverage means unmeasured. An empty array means measured with zero covered paths.

Join each complete full-run observation to the original decision and PR using trusted run metadata and matching repo, head and runner. Record every failed or errored test attempt omitted by that decision, including flaky failures followed by a pass. Count occurrences by (decision_id, event identity). Separately count affected (repo, PR) pairs. Use independently trusted full-run metadata to bind (repo, run ID, run attempt) to the expected decision, PR, head and runner. Missing linkage, a mismatch, an unrecognized test, or conflicting observations make the evidence incomplete. Surface that state to reporting and preserve already observed misses.

Persist flaky_classification on the miss as unknown, flaky or non_flaky. Use unknown until classification is available. Count every state immediately. Update classification in place under the same occurrence key, independently of attribution. An identical event redelivery must preserve both annotations. Record pending attribution immediately. Resolving it updates only attribution, preserving the original observation, identity and count.

Producers allow only the declared metadata. Paths are repository-relative. IDs must be safe to transmit exactly as discovered. Omit source, patches, logs, environment variables, literal credentials and sensitive parameter values even when embedded in a permitted identifier. Producers must use safe stable discovery IDs or fall back locally if exact safe identity is unavailable. Schema validation alone cannot detect a secret embedded in an ID. All customer tests and discovery run in customer CI.
