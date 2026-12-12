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
outer attempt ID. The first execution keeps the original identity. Later
executions include a one-based `occurrence` in the event and filename hash.
Coverage is omitted for every occurrence of a rerun node because the collector
spans the entire protocol.

Each file represents the completed runner reports for one execution of a node.
The filename hashes repo, head SHA, run ID, attempt ID, runner and node ID.
Atomic replacement makes delivery retries idempotent. A failed phase takes
precedence over a skipped phase. Phase outcomes preserve pytest's own
interpretation of xfail and xpass. A teardown failure can accompany a passing
call. A process killed before reporting completes may leave no event.

Full runs measure executed Python lines during each individual protocol,
including fixture setup and teardown, and retain only checkout-relative file
paths. This covers the pytest worker process, not child processes, collection
imports or native code. An existing tracer or coverage collector takes priority.
Missing coverage means unavailable or unrequested. An empty list means the
measurement observed no checkout files. Sink failures leave pytest in charge
of the exit status.

## Local provisional contract check

From this directory run `python -m pip install -e '.[test]'` and
`python -m pytest -q`. The tests use the installed entry point and only
repository-owned synthetic fixtures. They check the allowlisted JSON fields,
identity, retries, distinct attempts, phase outcomes, missing versus empty
coverage, file attribution and runner behavior under a broken sink.

After issue #1 merges, reconcile field names, outcome values, phase
representation, coverage shape, versioning and identity with the approved
test-events.v1 schema and validate emitted fixture artifacts against it.
