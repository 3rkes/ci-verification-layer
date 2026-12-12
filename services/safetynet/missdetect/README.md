# Synthetic safety-net miss detection

Run `go test ./...` in this directory with Go 1.23 or newer. Detect evaluates an in-memory snapshot of a single decision. The fixture clock starts at the synthetic change, observes the full run at hour 22 and evaluates supplied causal evidence at hour 23. This measures fixture time only.

Supply validated normalized events in original receipt order and an immutable full selection partition. Supply independently verified run bindings, including repository, revision, runner, inventory, decision, PR, run and attempt. A run appearing in its own payload is insufficient. Set snapshot completeness only after the scheduled observation has resolved. Mark missing, ambiguous or late evidence incomplete and preserve previously established observations when rebuilding the snapshot. Report completeness additionally requires terminal execution and complete delivery. A nil Total means unknown. Misses still lists confirmed occurrences.

Candidates are per-occurrence causal evidence supplied by the caller. A candidate list with competing or malformed revisions leaves attribution pending. A matching tested head alone supplies no causal evidence. Classifications and attribution can be updated by evaluating the same original snapshot with new evidence.

## Integration gates

Issue #21 must provide verified customer-scheduled full-run linkage, immutable decision and inventory bindings, attempt identities and completeness evidence. Missing or ambiguous linkage cannot establish a comparison. Issue #7 supplies revision-versioned coverage maps and stale-map detection. A coverage association alone cannot prove a causal revision. Separate storage and retraining integrations must provide a durable miss.v1 upsert keyed by decision and full event identity, preserve original observation and independent annotations, and establish an idempotent handoff with delivery acknowledgement and retry to the retraining consumer. This package returns records in memory. Durable writes, retraining delivery, team notification and independent causal evidence acquisition require integration and verification.
