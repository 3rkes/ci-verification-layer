# Local metadata database

From the checkout root, start PostgreSQL and apply the migration over the container's Unix socket:

```sh
docker compose -f infra/compose.yaml up -d --wait
docker compose -f infra/compose.yaml exec -T postgres psql -X -U postgres -d verification < db/migrations/001_metadata.up.sql
```

Reapplying the migration preserves existing rows. The down script uses the same command with `001_metadata.down.sql` and **deletes all metadata tables and their rows**. It retains the migration ledger. Stop with `docker compose -f infra/compose.yaml down`; the named volume persists.

`bash db/test.sh` runs synthetic checks in a disposable Compose project and removes its volume. The platform workflow discovers the same test through the component manifest.

Billing inputs are integer milliseconds per repository and source run. Preserve a stable source reference and calculation-method version for reconciliation. Corrections append a higher revision for the same run. Use only the highest revision per repository/run when aggregating. Negative savings remain visible. Pricing and invoice generation are outside this migration.

## Event storage fixture

Run `python3 db/prototype/test_draft_storage.py -v` from the repository root. The platform entrypoint runs it alongside the Postgres metadata migrations. The four synthetic JSON examples in `db/prototype/examples/` are byte-for-byte copies from `api/examples/` at merged contract commit `32b3e6b61cb2f7ed4e3aab5be6fde4d437901099`. This local in-memory prototype assumes schema-validated inputs.

| Contract fields | Fixture disposition |
|---|---|
| Event: repo, head_sha, runner, run_id, run_attempt_id, test_id, test_attempt | Exact immutable occurrence key. Distinct run attempts and in-run retries remain separate. |
| Event: version, result, observed_at, duration_ms, optional coverage | Preserve the full observation. Absent, empty, and populated coverage remain distinct. Conflicting redelivery marks the evidence incomplete. |
| Selection response | Retain the full immutable response including decision and inventory binding, selected selectors and each skipped test's typed reason. Index reasons by decision ID and opaque test ID. |
| Miss: decision_id and all seven event identity fields | One occurrence per decision and event. Independently supplied run metadata binds the decision, PR, head and runner. |
| Miss: version, pr, observed_at | Retain original observation. Report affected repository/PR pairs separately from occurrences. |
| Miss: attribution, flaky_classification | Pending attribution and unknown classification count immediately. Preserve the observation while resolving a commit or updating classification. Event redelivery preserves both annotations. |

Durable event and skip storage, its migration, and verification against a chosen backend remain open under #25. The Compose service hosts dashboard metadata only.
