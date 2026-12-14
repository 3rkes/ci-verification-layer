# P1 local byte and generation boundary

This worked design models one synthetic text/JSON pair. The caller fixes the
current generation before rendering. A trusted local writer records one receipt
per output at generation time, binding generation, native format and SHA-256
of the untouched bytes. Keep that record attached to the staged output in a
private, invocation-specific location. A verifier reopens each durable output
and compares it with its original receipt. Recreating a receipt at verification
time would make a stale output appear current. The example assumes an intact local ledger.

The independent expectation for fixture A is a text statement and a JSON number,
both zero, each followed by exactly one LF. Reproduce the golden digests in order:

```sh
printf 'observed=0\n' | sha256sum
printf '{"observed":0}\n' | sha256sum
```

Only the current pair passes. Removing the JSON LF preserves its decoded value
but changes the digest. Substituting fixture B's byte-identical JSON keeps the
digest but changes its generation. A JSON role on the text receipt and a missing
text receipt each invalidate the pair.

In a full report, check each native view independently against the scoped
evidence before accepting the pair. A receipt cannot establish missing scope,
coverage or retry attribution. Keep private source, raw job IDs and all derived
identifiers out of artifact names, metadata and encoded fields. Use fixed format
labels and fresh opaque generation values independent of source and job IDs.
All actual digests, receipts, artifacts and diagnostics stay local. D14 permits
only a P1 verdict and timing to leave that boundary. This fixture produces
neither a D14 verdict nor a timing measurement.

Design context at base `963b64ac7cd5a4301f150ea1ff37e120350ff167`:
[scope and retry handoff](https://github.com/3rkes/ci-verification-layer/issues/655),
[durable output boundary](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/adapters/ci/wasteacquisitiondesign/README.md),
and [D14](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/docs/decisions.md#d14--one-public-waste-report-acceptance-run).

## Reproduce the receipt comparisons

Use the two commands above and this third one for JSON without its final LF:

```sh
printf '{"observed":0}' | sha256sum
```

The independent expected SHA-256 values, in command order, are:

```text
T  8f310817f2552255bfa9b9f5c9df4fe6ff5e008db22decde597021e84662377d
J  e5214e0f26c4b22a8dff19d4a9ff48dc921ae10a0846cde51bd7c28ddcf937dd
K  e9e4557149b618ae588c45450fef2ffd5423c1e17636a63a3e9e36695b70a724
```

Fix current generation A independently. For each row, build the required text
tuple (A, text, reopened text digest) and JSON tuple (A, json, reopened JSON
digest). Compare each tuple with its corresponding generation-time receipt.
Accept the pair only if both comparisons match. Letters stand for synthetic
fixture constants only.

| Worked case | Reopened text / JSON digests | Text receipt | JSON receipt | Expected pair |
|---|---|---|---|---|
| Current pair | T / J | A,text,T | A,json,J | Accept |
| Identical JSON from prior generation | T / J | A,text,T | B,json,J | Reject, generation |
| JSON final LF removed | T / K | A,text,T | A,json,J | Reject, bytes |
| Text receipt carries JSON role | T / J | A,json,T | A,json,J | Reject, format |
| Missing text receipt | T / J | absent | A,json,J | Reject, missing receipt |
