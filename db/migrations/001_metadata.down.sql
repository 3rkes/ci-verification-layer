\set ON_ERROR_STOP on
BEGIN;
SELECT pg_advisory_xact_lock(250001);
SELECT to_regclass('public.schema_migrations') IS NOT NULL AS ledger_exists \gset
\if :ledger_exists
SELECT EXISTS (SELECT FROM public.schema_migrations WHERE version = 1) AS applied \gset
\if :applied
DROP TABLE public.billing_measurements;
DROP FUNCTION public.reject_billing_rewrite();
DROP TABLE public.repository_config, public.repositories, public.organizations;
DELETE FROM public.schema_migrations WHERE version = 1;
\endif
\endif
COMMIT;
