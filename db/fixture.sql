\set ON_ERROR_STOP on
BEGIN;
INSERT INTO organizations (name) VALUES ('Synthetic A'), ('Synthetic B');
INSERT INTO repositories (organization_id, provider_key, provider_repository_id, name) VALUES
    (1, 'provider-a', 'repo:001/B', 'fixture'),
    (1, 'provider-b', 'repo:001/B', 'other fixture');
DO $$
BEGIN
    BEGIN
        INSERT INTO repositories (organization_id, provider_key, provider_repository_id, name)
        VALUES (2, 'provider-a', 'repo:001/B', 'duplicate');
        RAISE EXCEPTION 'duplicate repository identity accepted';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
END $$;
INSERT INTO repository_config (repository_id) VALUES (1);
INSERT INTO billing_measurements
    (organization_id, repository_id, source_run_ref, revision, method_version, measured_at, baseline_ms, actual_ms)
VALUES (1, 1, 'fixture-run', 1, 'fixture-v1', now(), 60, 80),
       (1, 1, 'fixture-run', 2, 'fixture-v2', now(), 100, 80);
DO $$
BEGIN
    IF (SELECT mode FROM repository_config WHERE repository_id = 1) IS DISTINCT FROM 'disabled'
       OR (SELECT mode FROM effective_repository_mode WHERE repository_id = 1) IS DISTINCT FROM 'disabled'
       OR (SELECT mode FROM effective_repository_mode WHERE repository_id = 2) IS DISTINCT FROM 'disabled'
       OR (SELECT array_agg(saved_ms ORDER BY revision) FROM billing_measurements) <> ARRAY[-20, 20]::bigint[] THEN
        RAISE EXCEPTION 'unexpected settings or savings';
    END IF;
    BEGIN
        INSERT INTO billing_measurements (organization_id, repository_id, source_run_ref, revision,
            method_version, measured_at, baseline_ms, actual_ms)
        VALUES (2, 1, 'fixture-run', 3, 'fixture-v2', now(), 100, 80);
        RAISE EXCEPTION 'cross-organization measurement accepted';
    EXCEPTION WHEN foreign_key_violation THEN NULL;
    END;
    BEGIN
        UPDATE billing_measurements SET baseline_ms = 0;
        RAISE EXCEPTION 'billing history changed';
    EXCEPTION WHEN object_not_in_prerequisite_state THEN NULL;
    END;
END $$;
-- Opt-in is an explicit write. The migration rerun must preserve both modes.
UPDATE repository_config SET mode = 'shadow' WHERE repository_id = 1;
INSERT INTO repository_config (repository_id, mode) VALUES (2, 'selection');
COMMIT;
