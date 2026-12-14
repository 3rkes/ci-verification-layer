# Synthetic commit provenance fixture

Each case represents one synthetic change with two independently declared commits. The fixture joins explicit source records by commit and emits counts of changes in four buckets: human, agent, mixed and unknown. Complete evidence contributes one to exactly one known bucket. Identical repeats are harmless. A missing, conflicting or unrecognized source contributes one unknown change. Foreign records are ignored.

A zero in a bucket counts observed changes assigned to it. Missing evidence for a change increments unknown. These inputs and counts are test-only.

From the repository root, run the hosted selection job locally:

```sh
.github/scripts/run-area-tests.sh services/selection services/model
```

From `services/selection`, run the named fixture:

```sh
go test -count=1 -run '^TestSyntheticCommitProvenance$' -v ./wasteprovenancejoin
```

Hosted Go package: `github.com/3rkes/ci-verification-layer/services/selection/wasteprovenancejoin`.
