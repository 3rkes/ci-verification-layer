# Waste report snapshot visibility

From this directory, run the fictional in-memory fixture and its acceptance tests with Node.js 22.

```sh
node fixture.js
node --test fixture.test.js
```

The fixture prints one JSON object after each write attempt. Generation 1 stores both report records. The injected interruption in generation 2 leaves its summary in the store. The reader reports attempt 2 as incomplete and still displays both generation 1 records. After the clean third write, both visible records belong to generation 3. An interrupted first attempt yields a null latestComplete.

From the repository root, reproduce the Platform job with its configured toolchains:

```sh
.github/scripts/run-area-tests.sh services/wastereport services/ingest dashboard infra db
```
