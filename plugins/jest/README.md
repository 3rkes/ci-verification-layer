# Jest and Vitest test events

Add the absolute path to `jest.cjs` (Jest 30) or `vitest.mjs` (Vitest 4)
to the runner's configured reporters in the customer's existing CI job.
Keep the existing reporters, including `default` if used. The reporters
use only Node built-ins and write local files. Configure these job variables:

| Variable | Value |
| --- | --- |
| CIV_TEST_ID_MAP | Trusted private local inventory mapping file for this runner |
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

## Private discovery IDs

Reporting requires an explicit discovery/collector mapping. This local
interface is pending Lead acceptance and discovery integration. The trusted
caller must allocate opaque tokens independently of names and parameter
values, keep them stable for the same logical test, and use those exact tokens
in selection, inventory and event collection. Keep the private UTF-8 JSON file
outside artifact and log directories, immutable for the job. Create one file
per repository, head SHA and runner. A synthetic example follows.

```json
{
  "version": "civ-local-test-id-map.v1",
  "repo": "example/widgets",
  "head_sha": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
  "runner": "jest",
  "entries": [{
    "native_id": "[\"\",\"tests/math.test.js\",[\"arithmetic\",\"adds\"]]",
    "test_id": "civ_b4ea8c047deb44adb5435bbdc9982011"
  }]
}
```

For Jest and Vitest, discovery builds the private lookup string with
`JSON.stringify([projectName, repoRelativeFile, [...suiteTitles, caseTitle]])`.
Use the exact native strings, an empty project name for the default project,
and forward slashes in the path relative to `CVL_ROOT`. Entries must map
one-to-one to tokens matching `civ_[0-9a-f]{32}`. The file limit is 1 MiB,
with at most 10,000 entries and 8,192 UTF-8 bytes per private ID. The reporter
reads the map once at initialization. An absent, malformed, duplicate or
incorrectly bound map disables event emission. Unmapped cases and identical
title paths within one module are omitted, even if the ambiguous key has a
mapping. Duplicate titles in different files can be mapped independently.
Repeated JSON member names invalidate the whole map, including names that
decode to the same string. Only the approved token enters the event.

The caller must compare observed evidence with the expected inventory and
mark absent expected evidence incomplete. An empty or partial event directory
cannot establish zero misses. Jest uses native case callbacks for intermediate
retries and the module result for the final invocation. Vitest 4 module diagnostics combine
all retries or repeats into one elapsed time. Those cases are omitted.
Missing case evidence makes the observation incomplete for miss accounting.
Suite errors without case results remain visible in the native runner.

The reporter records a UTC observation time and native elapsed milliseconds,
rounded to the nearest integer. A declared skip or todo has result
`skipped` and zero execution time. Missing required execution metadata or
invalid job identity suppresses the observation. Per-test coverage is
unavailable through these reporter hooks, including on full runs. The
coverage field is absent. An empty array requires an isolated measurement. Adding a separate JS coverage
run requires a Lead-approved collection design and a customer opt-in. The
native run remains authoritative for outcomes and exit status. A Vitest
worker callback can precede teardown failure, so it cannot certify a final
attempt result.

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
