# Offline projection roster check

From the repository root, run the existing Platform discovery script with Go 1.23 and a race-capable C toolchain installed.

```sh
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off bash .github/scripts/run-area-tests.sh services/wastereport/projectionrostercheck
```

The [platform job at the base revision](https://github.com/3rkes/ci-verification-layer/blob/967065433d320730ae1d9904b14d894bfbefae89/.github/workflows/ci-platform.yml) discovers this module under services/wastereport. To print the named cases locally:

```sh
(cd services/wastereport/projectionrostercheck && GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -race -v -run '^TestProjectionRoster$' ./...)
```

[TestProjectionRoster](check_test.go) pins four expected identities independently of five synthetic deliveries. The pinned #283 capture has first/build at 61 seconds with an identical redelivery, second/build at 2 seconds, and unknown durations for first/missing and first/reversed. First and second denote attempts 1 and 2. Identity includes repository, tested revision, run, job and attempt. The seconds field is optional. The subtotal includes only measured durations. These local fixture fields have no shared schema or billing significance.

| Local case | Expected result |
|---|---|
| five_deliveries_exact_retry | One redelivery collapses, both attempts survive, two of four identities have measured durations totaling 63 seconds. |
| drop_first_missing | One expected identity missing, three observed, same measured subtotal. |
| drop_first_reversed | The other unknown identity missing, three observed, same measured subtotal. |
| substitute_unknown_attempt | Four observed, two timed, 63 seconds, one expected identity missing and one unexpected attempt. |
| conflict_preserves_second_build | A redelivery disputes the 61-second measurement. All four identities remain observed, the independent 2 seconds remain measured, and the result is explicitly incomplete. |
