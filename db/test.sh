#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
project="metadata-test-$$"
compose=(docker compose -p "$project" -f ../infra/compose.yaml)
trap '"${compose[@]}" down -v' EXIT
"${compose[@]}" up -d --wait
sql=("${compose[@]}" exec -T postgres psql -X -v ON_ERROR_STOP=1 -U postgres -d verification)
up=migrations/001_metadata.up.sql
down=migrations/001_metadata.down.sql
# Exercise a real v1 database before the independent clean-install test below.
"${sql[@]}" < testdata/001_metadata_legacy.sql
"${sql[@]}" <<'SQL'
INSERT INTO organizations (name) VALUES ('Synthetic upgrade');
INSERT INTO repositories (organization_id, provider_key, provider_repository_id, name)
SELECT 1, 'fixture', n::text, 'synthetic' FROM generate_series(1,4) AS n;
INSERT INTO repository_config (repository_id) VALUES (1);
INSERT INTO repository_config (repository_id, mode) VALUES (2, 'selection');
SQL
"${sql[@]}" < "$up"
"${sql[@]}" <<'SQL'
INSERT INTO repository_config (repository_id) VALUES (3);
DO $$ BEGIN
    IF (SELECT array_agg(mode ORDER BY repository_id) FROM effective_repository_mode)
        IS DISTINCT FROM ARRAY['disabled', 'disabled', 'disabled', 'disabled'] THEN
        RAISE EXCEPTION 'legacy, default or missing config activated a repository';
    END IF;
    IF (SELECT array_agg(legacy_mode ORDER BY repository_id) FROM repository_config)
        IS DISTINCT FROM ARRAY['shadow', 'selection', NULL] THEN
        RAISE EXCEPTION 'historical modes changed';
    END IF;
END $$;
UPDATE repository_config SET mode = 'shadow' WHERE repository_id = 1;
SQL
"${sql[@]}" < "$up"
"${sql[@]}" <<'SQL'
DO $$ BEGIN
    IF (SELECT array_agg(mode ORDER BY repository_id) FROM effective_repository_mode)
        IS DISTINCT FROM ARRAY['shadow', 'disabled', 'disabled', 'disabled'] THEN
        RAISE EXCEPTION 'rerun changed the explicit opt-in or enabled another repository';
    END IF;
END $$;
SQL
"${sql[@]}" < "$down"
"${sql[@]}" < "$up"
"${sql[@]}" < fixture.sql
"${sql[@]}" < "$up"
"${sql[@]}" <<'SQL'
DO $$ BEGIN
    IF (SELECT mode FROM effective_repository_mode WHERE repository_id = 1) IS DISTINCT FROM 'shadow'
       OR (SELECT mode FROM effective_repository_mode WHERE repository_id = 2) IS DISTINCT FROM 'selection' THEN
        RAISE EXCEPTION 'migration rerun changed explicit modes';
    END IF;
    IF (SELECT count(*) FROM billing_measurements) <> 2 THEN
        RAISE EXCEPTION 'migration rerun changed the fixture';
    END IF;
END $$;
SQL
"${sql[@]}" < "$down"
"${sql[@]}" < "$down"
"${sql[@]}" <<'SQL'
DO $$ BEGIN
    IF to_regclass('public.organizations') IS NOT NULL OR EXISTS (SELECT FROM schema_migrations) THEN
        RAISE EXCEPTION 'rollback incomplete';
    END IF;
END $$;
SQL
"${sql[@]}" < "$up"
"${sql[@]}" < fixture.sql
python3 prototype/test_draft_storage.py -v
PYTHONDONTWRITEBYTECODE=1 python3 clickhouse/test_storage.py "$project" -v
