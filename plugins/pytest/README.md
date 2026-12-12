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
| CIV_FULL_RUN | Set to 1 only for an actual full suite to enable tracing |

Use a pytest root matching the checkout and stable, non-sensitive node IDs
(including explicit safe parameter IDs). The node ID is emitted exactly.
Do not put secrets or customer data in IDs or repository paths. Configure a
distinct attempt ID for independently executing jobs with overlapping tests.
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
