# Pytest result plugin

Install this package in the environment that runs pytest in your CI. Its
pytest11 entry point observes the existing test run. It makes no network
requests. To produce private local JSON artifacts, supply all of these
environment variables before invoking pytest as usual.

| Variable | Meaning |
| --- | --- |
| CIV_EVENTS_DIR | Local artifact directory, preferably outside the checkout |
| CIV_REPO | Stable opaque repository identifier |
| CIV_HEAD_SHA | Full hexadecimal commit SHA |
| CIV_RUN_ID | Opaque CI run identifier |
| CIV_ATTEMPT_ID | Opaque execution attempt identifier, distinct for each re-execution |
| CIV_TEST_ID_MAP | Private local UTF-8 JSON file supplied by trusted discovery |
| CIV_FULL_RUN | Set to 1 only for an actual full suite to enable tracing |

Use a pytest root matching the checkout. Keep repository paths and CI identity
fields safe for reporting. Give independently executing jobs with overlapping
tests distinct attempt IDs.

## Private discovery map

The caller supplies a trusted regular file outside the artifact directory,
with a maximum size of 4 MiB. Keep it private to the customer's CI and out of
logs and uploads. This local interface awaits discovery integration and Lead
acceptance. A synthetic example follows.

```json
{
  "version": "civ-local-test-id-map.v1",
  "repo": "example/widgets",
  "head_sha": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
  "runner": "pytest",
  "entries": [
    {"native_id": "test_sample.py::test_left", "test_id": "civ_a15bf430da274d7498c025971db652f8"}
  ]
}
```

Discovery allocates an opaque `civ_` token with 32 lowercase hexadecimal
digits independently of the native name or parameter data. Keep that token
stable for the logical test across runs. Use the exact same token in the
selection inventory and the collector. The reporter looks up the complete
pytest node ID privately and writes only the approved token as `test_id`.
Map bindings must match the supplied repo, head SHA and runner exactly.
Missing files, malformed maps, extra or duplicate fields, and duplicate
native IDs or tokens disable reporting. Unmapped nodes produce no event;
mapped peers still report. The caller must compare observations with expected
inventory and treat missing evidence as incomplete.

## Results and coverage

In-process retries with pytest-rerunfailures 16.1 produce one event per
execution. Each new setup phase starts another occurrence under the same
outer `run_attempt_id`. Each execution has a one-based `test_attempt`.
Coverage is omitted for every occurrence of a rerun node because the collector
spans the entire protocol.

Each JSON file is a test-events.v1 observation. A setup or teardown failure
produces `error`; a failed test call produces `failed`. The timestamp is the
UTC finish time of the last observed phase. Duration sums pytest's phase
durations in milliseconds. A process killed before reporting completes may
leave no event. For redelivery, reuse the original file. Atomic filenames
hash the complete payload so conflicting observations for one identity remain
available for ingest to detect. Give a new CI execution its own run attempt ID.

Full runs measure executed Python lines during each individual protocol,
including fixture setup and teardown, and retain only checkout-relative file
paths. This covers the pytest worker process, not child processes, collection
imports or native code. An existing tracer or coverage collector takes priority.
Missing coverage means unavailable or unrequested. An empty list means the
measurement observed no checkout files. Sink failures leave pytest in charge
of the exit status.

## Contract check

From this directory in a checkout containing the merged API contracts, run
`python -m pip install -e '.[test]'` and `python -m pytest -q`. Every
emitted fixture artifact is checked against the repository's Draft 2020-12
schema with date-time validation. The tests also replay native rerun events
through the shared consumer to check deduplication, conflict detection and
distinct missed failures. Only repository-owned synthetic fixtures run.
