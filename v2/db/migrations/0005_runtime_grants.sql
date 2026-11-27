-- Runtime role privileges: narrow, read-only foundation for PR-03.
-- A deployment administrator grants this NOLOGIN role to the dedicated login principal.
DO $$ BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='operary_app') THEN
  CREATE ROLE operary_app NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
 END IF;
END $$;
GRANT USAGE ON SCHEMA platform TO operary_app;
GRANT EXECUTE ON FUNCTION platform.resolve_actor(uuid,text,text) TO operary_app;
GRANT SELECT ON platform.memberships,platform.site_grants,platform.sites TO operary_app;
GRANT SELECT ON platform.tenants TO operary_app;
-- No application rights to actors; identity resolution is exclusively through
-- the narrow SECURITY DEFINER resolver. No write permissions in PR-03.
