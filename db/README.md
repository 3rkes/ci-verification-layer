# Local metadata database

From the checkout root, start PostgreSQL and apply the migration over the container's Unix socket:

```sh
docker compose -f infra/compose.yaml up -d --wait postgres
docker compose -f infra/compose.yaml exec -T postgres psql -X -U postgres -d verification < db/migrations/001_metadata.up.sql
```

Reapplying the migration preserves existing rows. The down script uses the same command with `001_metadata.down.sql` and **deletes all metadata tables and their rows**. It retains the migration ledger. Stop with `docker compose -f infra/compose.yaml down`; the named volume persists.

`bash db/test.sh` runs synthetic checks in a disposable Compose project and removes its volume. The platform workflow discovers the same test through the component manifest.

Read `public.effective_repository_mode` for each registered repository. At upgrade, both historical modes are retained in `repository_config.legacy_mode` for audit. Every active `mode` starts at `disabled` (full suite only). A missing config also resolves to `disabled`. Only an explicit post-upgrade write to the active column records a new mode choice. Shadow opt-in remains subject to D6's replay gate. Version 1 recorded neither consent nor evidence of that gate, including for rows set to selection.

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

## Local ClickHouse v1 storage

From the checkout root, start the isolated service and apply the versioned migration:

```sh
docker compose -p verification-local -f infra/compose.yaml up -d --wait clickhouse
docker compose -p verification-local -f infra/compose.yaml exec -T clickhouse clickhouse-client --multiquery < db/clickhouse/001_events.up.sql
for message in selection event miss-pending; do
  python3 db/clickhouse/store.py verification-local < "db/prototype/examples/$message.json"
done
python3 db/clickhouse/store.py verification-local --expected-revision 1 < db/prototype/examples/miss-attributed.json
```

The named `events` volume holds the ClickHouse database. Use the local writer for every delivery. It serializes checks and synchronous inserts with a lock inside the single container. Direct SQL inserts bypass these guarantees. The caller validates messages against the merged schemas and supplies independently verified decision/PR/run linkage. The writer also checks that a miss matches a stored failure and decision-linked skip. Conflicts return an error to the caller and preserve the committed rows.

Query `verification_events.test_events_v1` for full event JSON and `skipped_tests_v1` for decision ID, test ID and typed reason. The skip view expands the atomic immutable decision row. Each row of `misses_v1` is one occurrence. Reconstruct its message from `observation_json`, `attribution_json` and `classification`. For affected PR counts, group observations by repo and PR. Annotation changes take the current revision and the full updated miss. The revision check rejects stale edits and accepts a replay of the same committed revision. Retain the other annotation when changing one. `miss_history_v1` keeps earlier revisions.

Pause writers before schema changes. Rerunning the up migration completes partially applied DDL and preserves existing rows. For a disposable local database, **the down migration deletes the event, decision and miss history tables**. Run the same migration command with `001_events.down.sql`, then reapply the up migration for empty tables. To retain data across container recreation, keep the named volume.

Run `bash db/test.sh` from the checkout root for the Postgres and ClickHouse checks, including rereading the records after ClickHouse container recreation. The Compose services use isolated networks with no published ports.
