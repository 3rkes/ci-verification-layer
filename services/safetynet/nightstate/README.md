# Expected nightly evidence

From the repository root, run the offline suite with Python 3.10 or newer.

```sh
python3 -B -m unittest discover -s services/safetynet/nightstate -v
```

Call `nightstate.evaluate` with the expected revision, run and window binding, the entire expected suite and its selected subset, a configured deadline, an as-of minute, and synthetic snapshots. Minutes are elapsed from the expected start. Binding fields are exact opaque identifiers. Only snapshots for all three identifiers received by the as-of minute contribute.

Supply a separate `Terminal(binding, minute, attempts)` from an independent full-suite completion record. Its inventory lists every executed (test, attempt), including retries. Never construct this record from result rows. Final counts require the exact bound inventory, every suite test, and one consistent outcome per attempt. Completion time is when the terminal record and all required results have arrived. A missing record, conflicting outcomes, or missing or extra attempts leave final counts unknown.

Identical deliveries count once. Each unambiguous failed attempt contributes to observed hits or misses, including failures before a passing retry. A conflict excludes that attempt from the confirmed lower bound. Other confirmed failures still count. Outstanding evidence at the deadline alerts, and late completion retains the deadline alert.

The #53 checkpoints cover timing and accounting. That fixture supplies neither terminal records nor attempt provenance. The test adds hand-authored synthetic inventories and terminal times independently of result rows. Additional controls withhold an earlier attempt, change bindings and introduce conflicts. Production evidence collection and detection and attribution of real misses within 24 hours remain unverified.
