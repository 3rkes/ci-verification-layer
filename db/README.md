# Local metadata database

From the checkout root, start PostgreSQL and apply the migration over the container's Unix socket:

```sh
docker compose -f infra/compose.yaml up -d --wait
docker compose -f infra/compose.yaml exec -T postgres psql -X -U postgres -d verification < db/migrations/001_metadata.up.sql
```

Reapplying the migration preserves existing rows. The down script uses the same command with `001_metadata.down.sql` and **deletes all metadata tables and their rows**. It retains the migration ledger. Stop with `docker compose -f infra/compose.yaml down`; the named volume persists.

`bash db/test.sh` runs synthetic checks in a disposable Compose project and removes its volume. The platform workflow discovers the same test through the component manifest.

Billing inputs are integer milliseconds per repository and source run. Preserve a stable source reference and calculation-method version for reconciliation. Corrections append a higher revision for the same run. Use only the highest revision per repository/run when aggregating. Negative savings remain visible. Pricing and invoice generation are outside this migration.

Issue #1 tracks the contracts for test events, misses and decision-linked skip reasons. The local Postgres migration covers dashboard metadata only.

## Provisional storage fixture

The local platform test also runs `python3 db/prototype/test_draft_storage.py -v` (standalone command from the repository root). This in-memory model exercises storage semantics for already validated synthetic messages from draft PR #37 at `c75a38896975112e8e3b3c123ebca28571a11b54`. It assumes the caller has verified the full-run/PR association. It stores the opaque repository identity exactly as supplied. It models immediate pending miss counts, attribution resolution, immutable skip reasons and conflict detection for repeated deliveries. No event-store migration is installed. Reconcile the fixture with the approved contract before choosing a durable implementation.
