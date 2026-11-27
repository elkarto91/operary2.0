-- Narrow actor resolution function; execute only with verified issuer/subject.
-- SECURITY: migration owner must be trusted, no caller-controlled role claims.
CREATE OR REPLACE FUNCTION platform.resolve_actor(
 requested_tenant uuid, verified_issuer text, verified_subject text
) RETURNS TABLE(actor_id uuid, display_name text)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, platform
AS $$
 SELECT a.id,a.display_name
 FROM platform.actors a
 JOIN platform.tenants t ON t.id=a.tenant_id
 WHERE a.tenant_id=requested_tenant AND a.issuer=verified_issuer
   AND a.external_subject=verified_subject
   AND a.status='active' AND t.status='active'
   AND EXISTS(SELECT 1 FROM platform.memberships m
     WHERE m.tenant_id=a.tenant_id AND m.actor_id=a.id)
$$;
REVOKE ALL ON FUNCTION platform.resolve_actor(uuid,text,text) FROM PUBLIC;
-- Provisioning must GRANT EXECUTE only to the runtime database role.
