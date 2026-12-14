\set ON_ERROR_STOP on
BEGIN;
SELECT pg_advisory_xact_lock(250001);
CREATE TABLE IF NOT EXISTS public.schema_migrations (
    version integer PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
);
SELECT NOT EXISTS (SELECT FROM public.schema_migrations WHERE version = 1) AS pending \gset
\if :pending
CREATE TABLE public.organizations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL CHECK (btrim(name) <> '')
);
CREATE TABLE public.repositories (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    organization_id bigint NOT NULL REFERENCES public.organizations,
    provider_key text NOT NULL CHECK (btrim(provider_key) <> ''),
    provider_repository_id text NOT NULL CHECK (btrim(provider_repository_id) <> ''),
    UNIQUE (provider_key, provider_repository_id),
    name text NOT NULL CHECK (btrim(name) <> ''),
    UNIQUE (organization_id, id)
);
CREATE TABLE public.repository_config (
    repository_id bigint PRIMARY KEY REFERENCES public.repositories,
    mode text NOT NULL DEFAULT 'shadow' CHECK (mode IN ('shadow', 'selection')),
    always_run_tests text[] NOT NULL DEFAULT '{}'
);
-- Each version is a complete measurement. A correction appends a new version.
CREATE TABLE public.billing_measurements (
    organization_id bigint NOT NULL,
    repository_id bigint NOT NULL,
    source_run_ref text NOT NULL CHECK (btrim(source_run_ref) <> ''),
    revision integer NOT NULL CHECK (revision > 0),
    method_version text NOT NULL CHECK (btrim(method_version) <> ''),
    measured_at timestamptz NOT NULL,
    recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    baseline_ms bigint NOT NULL CHECK (baseline_ms >= 0),
    actual_ms bigint NOT NULL CHECK (actual_ms >= 0),
    saved_ms bigint GENERATED ALWAYS AS (baseline_ms - actual_ms) STORED,
    PRIMARY KEY (repository_id, source_run_ref, revision),
    FOREIGN KEY (organization_id, repository_id) REFERENCES public.repositories (organization_id, id)
);
CREATE FUNCTION public.reject_billing_rewrite() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'billing measurements are append-only' USING ERRCODE = '55000';
END;
$$;
CREATE TRIGGER billing_append_only BEFORE UPDATE OR DELETE OR TRUNCATE
    ON public.billing_measurements FOR EACH STATEMENT EXECUTE FUNCTION public.reject_billing_rewrite();
INSERT INTO public.schema_migrations (version) VALUES (1);
\endif

-- Upgrade v1 installations and finish fresh installs before the transaction commits.
SELECT NOT EXISTS (SELECT FROM public.schema_migrations WHERE version = 2) AS mode_pending \gset
\if :mode_pending
-- Keep the original value as historical data. The active column starts disabled
-- for every existing row; v1 recorded neither consent nor replay eligibility.
ALTER TABLE public.repository_config RENAME COLUMN mode TO legacy_mode;
ALTER TABLE public.repository_config
    ALTER COLUMN legacy_mode DROP DEFAULT,
    ALTER COLUMN legacy_mode DROP NOT NULL,
    ADD COLUMN mode text NOT NULL DEFAULT 'disabled'
        CHECK (mode IN ('disabled', 'shadow', 'selection'));

CREATE VIEW public.effective_repository_mode AS
SELECT r.id AS repository_id, COALESCE(c.mode, 'disabled') AS mode
FROM public.repositories AS r
LEFT JOIN public.repository_config AS c ON c.repository_id = r.id;

INSERT INTO public.schema_migrations (version) VALUES (2);
\endif
COMMIT;
