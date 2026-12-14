# Offline synthetic capture versions

This design note describes the [#502 fixture](https://github.com/3rkes/ci-verification-layer/tree/f44fe7f0b62ce4d9a620a1bc873d52c2c993f7bf/cli/wastecaptureformat) at `f44fe7f0b62ce4d9a620a1bc873d52c2c993f7bf`. Its scope is local review of synthetic captures. Production adapter behavior is outside its scope.

## Version selection

The fixture reads the top-level `schemaVersion` before validating totals or creating output. It supports the JSON number `1` and requires `observedMinutes` to be a nonnegative safe integer. A positive safe integer greater than 1 yields `unsupported capture version`. A missing version or a value such as the string `"1"` yields `invalid capture version`. Repeated top-level version keys, including equivalent JSON escapes, yield `ambiguous capture version`. Nested metadata keys do not select a version.

## Hand-worked examples

The envelopes and minute values below are illustrative. Each cold case starts with only `input.json` in a temporary working directory and supplies `output` as the destination.

| Case | Synthetic `input.json` | Exit | Stdout | Stderr | Expected provider calls | Artifacts |
| --- | --- | ---: | --- | --- | ---: | --- |
| Supported | `{"schemaVersion":1,"observedMinutes":11}` | 0 | Absolute path to a fresh `output/run-*` directory followed by one newline | Empty | 0 | Exactly `report.json` and `report.txt` in that directory |
| Unsupported | `{"schemaVersion":2,"observedMinutes":731,"fullMinutes":900}` | 1 | Empty | `unsupported capture version` followed by one newline | 0 | `output` is absent. Only `input.json` remains. |

For the supported case, let `R` be the basename of the printed directory. The JSON report has `scope` equal to `synthetic fixture`, `invocation` equal to `R`, `observedMinutes` equal to `11`, and `fullMinutes` equal to `null`. The text report has four newline-terminated lines in order: `synthetic fixture`, the value of `R`, `Observed minutes: 11`, and `Full minutes: unknown`.

For a reuse check, keep the supported pair and invoke the unsupported capture against the same output directory. Expect exit 1, the same rejection on stderr, empty stdout, zero provider calls, no new run directory, and both original files byte-for-byte unchanged. Consume a pair only from the path printed by that invocation after exit 0.

## Offline review

From the repository root at the pinned commit, with Node 22 available, run `cd cli/wastecaptureformat && node --test --test-reporter=spec`. The existing tests launch a fresh subprocess with an empty environment and check exit status, both output streams, cold artifact absence, fresh pairs, and preservation of earlier bytes.

Review `cli/wastecaptureformat/capture.mjs` alongside the tests for the provider boundary. Its only imports are `node:fs` and `node:path`, and both paths above complete locally. The fixture exposes no provider counter. To test that boundary in an adapter harness, use a local provider double that increments a counter and fails on entry. Reset the counter before each invocation and assert its final value is exactly 0 alongside the exit and artifact checks. This is a proposed assertion, not a measurement from the checked-in suite.
