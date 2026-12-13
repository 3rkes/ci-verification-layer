# Offline ingest counters

Run from the repository root with Python 3 and its standard library.

```sh
python3 -B services/ingest/countfixture/check.py -v
```

Seven synthetic deliveries represent four distinct logical IDs. All three outcomes
share that four-ID denominator: accepted 2/4, rejected 1/4, unknown 1/4.
Each identical retry preserves both the denominator and its outcome count.
The empty prefix has zero counts and a zero denominator. A conflicting outcome
for one ID or an unsupported label makes the fixture invalid.

The four checks cover every delivery prefix, full replay, conflicting outcomes,
and unsupported labels. They exercise in-memory accounting over fixed test data.
Production classification, persistence, concurrency, throughput, and integration
with #85 are outside the evidence supplied by this fixture.
