# Waste report summary round trip

The fictional read-only report in `testdata/summary.json` displays the repository, UTC window, contributing run and job IDs, and observed minutes. From this folder, reproduce the JSON output and the acceptance cases offline with Go 1.23:

```sh
GOPROXY=off go test -v -count=1 ./...
```

The independent ledger includes a job at each boundary, one just before each boundary, and a job from another repository. Only two observations contribute to the nine-minute total. The consumer checks the serialized summary against that ledger, including string identities and both endpoints. The negative cases retain the same total.

From the repository root, run the Platform workflow command with `GOFLAGS=-v` to see named Go cases:

```sh
GOFLAGS=-v .github/scripts/run-area-tests.sh services/wastereport services/ingest dashboard infra db
```
