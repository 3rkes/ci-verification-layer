# Two-output waste report review inputs

Reviewed main at `a18b6d0ffb16dc1afcc731ac986bdfc58852d684`. All examples below are synthetic. The review question is whether the requested invocation produced both durable outputs for the same capture and whether an independent ledger supports their contents.

| Input | What a reviewer can reuse |
| --- | --- |
| Native renderer | Inspect the [November text](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/wastereport/exactdurationrender/snapshots/november.txt) and [November JSON](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/wastereport/exactdurationrender/snapshots/november.json) separately against the [renderer projection](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/services/wastereport/exactdurationrender/fixtures/november.json). The snapshots expose coverage, counts, units and unknowns. The [native field omission controls](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/replay/wastetracefield/visible.test.js) show why a correct JSON export or sidecar cannot fill an omitted visible text field. |
| Independent ledger | The [handwritten execution roster](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/replay/wasteartifactoracle/artifact.test.js) pins the [transcript](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/api/history/transcript.json) by blob ID and keys each execution by repository, workflow, run, attempt and job. Its normalized example adds retry seconds. Only compare fields actually present in each native format. |
| Invocation and output identity | The [manifest controls](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/replay/wastemanifestoracle/provenance.test.js) check one text and one JSON byte digest against the record selected independently for the expected capture, invocation, repository and half-open window. Their sample bytes belong to that fixture. |
| Clock | The [receipt](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/replay/wastephaseclock/fixture.json) and [audit](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/replay/wastephaseclock/audit.js) exercise ordered start, first read, distinct durable outputs and end on one invocation clock. Setup takes 1,200,000 ms separately. End minus start is 900,999 − 1,000 = 899,999 ms. Exactly 900,000 ms fails the strict deadline. |

## Hand checks

1. **Positive field check.** Count four ledger identities. The initial build contributes 61 seconds and its retry contributes 2. Missing and reversed intervals contribute two unknown durations. Confirm 63 observed seconds, 2/4 timed and 0/4 priced independently in each November snapshot. Full count, full duration and actual billing remain unknown in text and null in JSON. This reproduces field agreement only.
2. **One stale revision.** In the manifest fixture choose the caller's expected `sample-A/print-1` record. Keep its text and substitute JSON from `print-2` of the same capture. Both JSON samples say 63 seconds and partial. The substituted digest starts `56e08ba7`; the trusted JSON pin starts `b521aff1`. Reject the pair. A text-only swap likewise fails the text pin. Substituting the verifier record alone compares copy 1 against copy 2 pins. Independently pin the text revision, JSON revision and verifier/ledger revision for the requested capture; any missing or stale revision leaves the joint result unverified. Apply the same rule to clock evidence: a durable receipt from another invocation cannot supply a missing completion.
3. **Whole-bundle substitution (paper example).** Request repo A, invocation X. Both reports and their verifier instead describe repo B, invocation Y, the same window and 12 seconds. All three agree internally. Compare repository and invocation to the caller's independent request first: B differs from A and Y differs from X. Reject before crediting fields or elapsed time. This is a hypothetical review control.

## Offline reproduction

From the root of an existing checkout, these commands display the exact reviewed objects without running repository code.

```sh
rev=a18b6d0ffb16dc1afcc731ac986bdfc58852d684
git show "$rev:replay/wasteartifactoracle/artifact.test.js"
git show "$rev:services/wastereport/exactdurationrender/snapshots/november.txt"
git show "$rev:services/wastereport/exactdurationrender/snapshots/november.json"
git show "$rev:replay/wastemanifestoracle/provenance.test.js"
git show "$rev:replay/wastephaseclock/fixture.json"
git show "$rev:replay/wastephaseclock/audit.js"
```

**Missing evidence.** These independent fixtures supply no common receipt binding the two November snapshot byte revisions, the independent ledger revision and the clock to one actual report invocation for the caller's requested repository and capture. Real 30-day coverage, correct durable delivery in under 15 minutes, billing and realized savings remain unverified.
