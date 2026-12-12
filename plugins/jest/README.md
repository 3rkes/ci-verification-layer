# Jest and Vitest test events

Add the absolute path to `jest.cjs` (Jest 30) or `vitest.mjs` (Vitest 4)
to the runner's configured reporters in the customer's existing CI job.
Keep the existing reporters, including `default` if used. The reporters
use only Node built-ins and write local files. Configure these job variables:

| Variable | Value |
| --- | --- |
| CVL_ROOT | Absolute checkout root used for repository-relative test identity |
| CVL_EVENTS_DIR | Dedicated local output directory outside the test tree |
| CVL_REPO_ID | Opaque repository ID |
| CVL_HEAD_SHA | Tested commit, 40 lowercase hexadecimal characters |
| CVL_RUN_ID | Opaque ID for this CI run |
| CVL_ATTEMPT_ID | Opaque ID for this execution attempt, reused only for redelivery |

Supply non-secret identifiers. Use distinct project names when multiple runner
projects execute the same file. Each JSON file contains one final case result.
Its key binds repo, commit, run, attempt, runner and test ID. An atomic rename
publishes the record. Replaying the same result replaces the same file.
The test ID hashes runner, project, relative file, nested names and the
occurrence index for identical names within the file. For those identical
cases identity depends on their order in the module result. Runner-internal
retries contribute their final case status. Suite errors without case results
remain visible in the native runner. Reporting errors are best effort.

## Provisional local contract

From this folder run `npm ci && npm test` on Node 22. The tests compare
native JSON results and exit codes from repository fixtures with reporting
disabled, enabled and pointed at a failing sink. They check the field
allowlist, context, outcomes, opaque IDs, redelivery and separate attempts.

The chosen reporter hooks expose case results and lack isolated per-case
coverage. Coverage is omitted on all runs, including full runs. An absent
field means unknown. A measured empty set would require a successful isolated
measurement. Per-test coverage on selected full runs remains outstanding.

Once issue #1 publishes the schema, validate the fixture events against
`api/`, reconcile the envelope, field names, identifier and outcome constraints,
coverage representation and idempotency key with ingest, then run the same
fixture matrix. The local contract is provisional.
