# Synthetic attempt evidence

Pass normalized, whole-attempt summaries for a provider-scoped run to `Classify`.
Use a distinct run namespace for each provider and repository. The fixture keeps
the original duration, two seconds from a proven later attempt, and a separate
unknown duration. Unknown summaries remain available for audit. Neither arrival
order nor minute establishes which attempt ran first.

Reproduce from the repository root with Go 1.23:

```sh
cd services/ingest/wasteevidenceledger
go vet ./... && go test -race -count=1 -json ./...
```
