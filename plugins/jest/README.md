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
| CVL_HEAD_SHA | Tested commit, 40 or 64 lowercase hexadecimal characters |
| CVL_RUN_ID | Opaque ID for this CI run |
| CVL_ATTEMPT_ID | Opaque ID for this execution attempt, reused only for redelivery |

Supply non-secret identifiers. Use distinct project names when multiple runner
projects execute the same file. Each JSON artifact is one observed case
attempt. The consumer keys it by repo, commit, runner, run ID, run attempt
ID, test ID and one-based test attempt. Files are named by payload digest
and published atomically. Identical deliveries share one file. Conflicting
payloads survive as separate files for the consumer to flag.

The test ID hashes runner, project, repository-relative file, nested names
and occurrence within the module result for identically named cases. Jest
uses native case callbacks for intermediate retries and the module result
for the final invocation. Intermediate retries for indistinguishable titles
in one file cannot be joined safely. Vitest 4 module diagnostics combine
all retries or repeats into one elapsed time. Those cases are omitted.
Missing case evidence makes the observation incomplete for miss accounting.
Suite errors without case results remain visible in the native runner.

The reporter records a UTC observation time and native elapsed milliseconds,
rounded to the nearest integer. A declared skip or todo has result
`skipped` and zero execution time. Missing required execution metadata or
invalid job identity suppresses the observation. Per-test coverage is
unavailable through these reporter hooks, including on full runs. The
coverage field is absent. An empty array requires an isolated measurement.

## Contract verification

On Node 22, run `npm ci && npm test` from this folder. The fixture tests use
Ajv with date-time format assertions to validate every emitted record against
`api/test-events.v1.schema.json` from the repository checkout. When testing
a feature branch that predates the schema, set `CVL_TEST_SCHEMA` to the
absolute path of that file in a checkout of the approved main revision.

The matrix compares native results and exit codes for both runners with
reporting disabled, enabled and pointed at a failing sink. It exercises
passing, failing, skipped, todo and retrying cases, distinct CI attempts
and identical redelivery. The validator and runner packages are development
dependencies. Customer reporter code uses only Node built-ins.
