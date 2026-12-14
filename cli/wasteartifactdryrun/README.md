# Offline waste report dry run

From the repository root, run the named integration cases and inspect a cold invocation:

```sh
cd cli/wasteartifactdryrun
node --test --test-reporter=spec
entry="$PWD/dry-run.mjs"
node_bin="$(command -v node)"
work="$(mktemp -d)"
(cd "$work" && env -i "$node_bin" "$entry" complete && cat report.txt report.json)
```

For an incomplete result, repeat the invocation in a fresh empty directory with
`pending-json`, `missing-json`, or `old-json` in place of `complete`. Exit 1
and a null elapsed value indicate incomplete evidence. Existing files are never
overwritten. The fixture reads no history, credentials or provider data.

The selected repository is synthetic/example over the UTC interval
[2026-01-01T00:00:00Z, 2026-01-02T00:00:00Z). Each process creates a fresh
invocation ID. The fake writers return receipts after exclusive local writes.
Their fixed synthetic ticks model independent completion: the latest tick
(147) minus invocation start (100) gives 47 synthetic seconds. The local writes
provide no durability guarantee. Seven known minutes are a subtotal. The full
total is unknown. All cases leave the real 15-minute criterion unmeasured and
unverified. No production path or wall-clock measurement participates.
