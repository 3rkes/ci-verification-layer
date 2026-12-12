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
"${sql[@]}" < "$up"
"${sql[@]}" < fixture.sql
"${sql[@]}" < "$up"
"${sql[@]}" <<'SQL'
DO $$ BEGIN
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
