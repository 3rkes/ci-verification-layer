# Offline capture format fixture

From the repository root, run the cold subprocess acceptance cases offline:

```sh
cd cli/wastecaptureformat
node --test --test-reporter=spec
```

Each case creates a temporary working directory and launches Node with an empty
environment. The CLI accepts a local JSON capture path and an output directory.
Only integer schema version 1 is supported. A successful invocation prints its
fresh report directory after writing both files. Read that directory only after
exit status 0. Rejection prints a fixed reason on stderr and leaves stdout empty.

The future-version case supplies fictional totals. The control reports synthetic
observed minutes and leaves the full total unknown. This exercises fixture format
behavior only. There is no production integration, provider client or network
lookup. The Integration runner discovers this package under cli and runs npm test.
Repeated top-level schemaVersion keys, including equivalent Unicode escapes,
produce `ambiguous capture version` before the CLI inspects observed minutes.
Nested metadata keys do not select the capture format.
