# JUnit descriptor fixture

Run from the repository root with Go 1.20 or later and `python3` on PATH.

```sh
(cd adapters/ci/descriptorfixture && GOWORK=off GOPROXY=off go test -count=1 -v ./...)
```

The isolated Go module exposes ten named Python standard-library tests to hosted
CI. Each Go subtest invokes one fully qualified Python test method. A missing
module, class or required method fails the check. Disabling Go test result
caching ensures edits to the Python files are exercised on each invocation.

`candidate_descriptor(expected, report_name, descriptors)` takes the expected
identity separately from the complete list of synthetic producer records.
Repository, workflow ID, commit, run ID, attempt and report name must match
exactly. The allowlist contains only the literal `junit.xml`.

| Fixture input | Inclusive limit |
|---|---|
| Descriptor count | 0–128 records per lookup |
| Repository | Up to 140 ASCII characters including the owner/name separator |
| Report name | 1–128 characters, compared literally |
| Workflow ID, run ID, attempt | Integers from 1 through 9223372036854775807 |
| Commit | Exactly 40 lowercase hexadecimal characters |

An over-limit or malformed record makes the entire lookup indeterminate.
Well-formed records with other report names are ignored. A missing report,
stale same-name binding, duplicate or conflicting same-name binding returns
`None`. These limits apply to this fixture only.

A candidate records agreement between the supplied metadata and the separate
expectation. The caller supplies the complete list and its provenance. The
matcher cannot authenticate a producer or detect an omitted record. It performs
no provider lookup, artifact download, byte inspection or JUnit parsing. It
uses no credentials, network, external data or third-party code. A candidate
establishes no run completion, verified execution, test outcome, duration or
coverage. It contributes zero eligible observations to #44 and changes no
replay limits, permissions, selection behavior or shadow behavior.
