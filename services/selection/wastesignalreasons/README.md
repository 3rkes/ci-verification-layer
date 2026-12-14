# Missing-input reasons

This offline Go fixture checks one fictional input at a time. Each input has a lineage, an attempt and two populated revision fields. Only direct lineage is supported. The first applicable condition supplies a fixed reason token. Check lineage first because it determines whether the evidence source is supported, then attempt because it identifies the execution, then agreement between the reported and tested revisions.

| Lineage | Attempt | Reported / tested | Expected primary reason |
|---|---|---|---|
| direct | try-a | rev-a / rev-a | empty string (valid control) |
| via-fox | try-a | rev-a / rev-a | `unsupported_lineage` |
| direct | absent | rev-a / rev-a | `missing_attempt` |
| direct | try-a | rev-a / rev-b | `inconsistent_revisions` |
| via-fox | absent | rev-a / rev-a | `unsupported_lineage` |
| via-owl | try-b | rev-b / rev-c | `unsupported_lineage` |
| direct | absent | rev-b / rev-c | `missing_attempt` |
| via-owl | absent | rev-b / rev-c | `unsupported_lineage` |

From the repository root, run:

```sh
cd services/selection
go test -count=1 -v ./wastesignalreasons -run '^TestPrimaryReason$'
go vet ./...
go test -race ./...
```

The focused command should report eight passing subtests. The Selection workflow discovers the package through this module's `./...` pattern.
