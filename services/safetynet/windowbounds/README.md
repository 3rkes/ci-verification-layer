# Nightly window fixture

The window uses UTC epoch milliseconds. A scheduled start belongs to [start, end).
A receipt first observed at or after end is late. A later receipt can identify
an attempt while preserving its missed deadline. Distinct attempts keep
attribution ambiguous. The record describes schedule timing only.

From the repository root run
`npm_config_offline=true .github/scripts/run-area-tests.sh services/safetynet/windowbounds`.
The manifest runner discovered package.json and reported 13 tests, 13 passed,
0 failed and 0 skipped with Node 24.22.3. The shadow CI job runs the same
manifest runner on Node 22 across the full area. This local result covers only
the synthetic window fixture.
