# Canceled-job window fixture

Run `npm ci --offline && npm test` here. The Integration area runner discovers the private package and prints the named tests.

The independent synthetic roster lists each expected opaque job ID exactly once. IDs match case-sensitively without coercion. Each roster entry supplies start and end (integer Unix milliseconds or null) and an explicit boolean neverStarted. Observations separately declare canceled or never-started for an exact ID. No provider inputs are used.

Window membership uses start in [2026-01-01T00:00:00Z, 2026-01-02T00:00:00Z). A matching canceled start contributes one row. Its value is the full known duration in milliseconds, or null when timing is unknown. A confirmed never-started job has neither timestamp and contributes no row. A complete all-never-started roster has zero started jobs.

Completeness describes start accounting. An unresolved start, unsupported or missing declaration, conflicting evidence, or foreign observation makes the exact denominator null. Verified rows remain visible. Repeated identical declarations count once. Conflicting declarations or duplicate roster identities quarantine that ID. An invalid end retains the verified start with unknown timing and flags incomplete evidence.

Both inputs are array receipts. An explicit empty roster (`[]`) verifies that there are no expected jobs. A missing or malformed receipt leaves the denominator unknown. Malformed rows also leave it unknown, while independently verified jobs remain visible.

In [the shared history contract](../../../docs/history-design.md), `completed` covers terminal executions of any conclusion, including a job canceled after starting. The fixture's local `canceled` declaration still requires independent start evidence. Its local `never-started` declaration requires independent confirmation and absent timestamps, corresponding to shared `not_run`, which contributes no duration or modeled charge. An absent start alone proves neither state.
