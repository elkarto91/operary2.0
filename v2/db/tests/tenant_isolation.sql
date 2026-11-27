-- Integration test: execute against disposable PostgreSQL 16+ AFTER migrations.
-- This is test-only role provisioning. Never expose this role in production.
\set ON_ERROR_STOP on

DO $$
BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='operary_rls_test') THEN
   CREATE ROLE operary_rls_test NOLOGIN NOSUPERUSER NOBYPASSRLS;
 END IF;
END $$;

GRANT USAGE ON SCHEMA platform, siteatlas, execution TO operary_rls_test;
GRANT SELECT ON platform.tenants TO operary_rls_test;
GRANT SELECT, INSERT, UPDATE ON platform.sites, platform.actors, platform.inbox_messages, platform.outbox_messages TO operary_rls_test;
GRANT SELECT, INSERT ON platform.audit_events TO operary_rls_test;
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA siteatlas TO operary_rls_test;
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA execution TO operary_rls_test;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA siteatlas,execution TO operary_rls_test;

-- Create fixture tenants as migration/db owner, not as application principal.
INSERT INTO platform.tenants(id,slug,name) VALUES
('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','tenant-a','Synthetic tenant A'),
('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','tenant-b','Synthetic tenant B');

INSERT INTO platform.sites(tenant_id,id,site_code,display_name) VALUES
('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','a1111111-1111-4111-8111-111111111111','A-01','Synthetic Site A'),
('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','b2222222-2222-4222-8222-222222222222','B-01','Synthetic Site B');

-- No context means no rows for all RLS-protected tables.
BEGIN;
SET LOCAL ROLE operary_rls_test;
DO $$
BEGIN
  IF (SELECT count(*) FROM platform.sites) <> 0 THEN
     RAISE EXCEPTION 'FAIL: no-context leaked site records';
  END IF;
  IF (SELECT count(*) FROM platform.tenants) <> 0 THEN
     RAISE EXCEPTION 'FAIL: no-context leaked tenant records';
  END IF;
END $$;
ROLLBACK;

-- Tenant A sees only A, and malicious cross-tenant writes fail, even with broad role grants.
BEGIN;
SET LOCAL ROLE operary_rls_test;
SELECT set_config('app.tenant_id','aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',true);
DO $$
BEGIN
  IF (SELECT count(*) FROM platform.sites) <> 1 THEN
    RAISE EXCEPTION 'FAIL: incorrect tenant A site visibility';
  END IF;
  IF EXISTS (SELECT 1 FROM platform.sites WHERE site_code='B-01') THEN
    RAISE EXCEPTION 'FAIL: tenant B site leaked';
  END IF;
END $$;

DO $$
BEGIN
 BEGIN
  INSERT INTO platform.sites(tenant_id,site_code,display_name)
  VALUES('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','ILLEGAL','cross-tenant');
  RAISE EXCEPTION 'FAIL: cross-tenant insert succeeded';
 EXCEPTION WHEN insufficient_privilege THEN
  NULL;
 END;
END $$;

DO $$
BEGIN
 BEGIN
  UPDATE platform.sites SET display_name='Hacked' WHERE site_code='B-01';
  IF FOUND THEN
    RAISE EXCEPTION 'FAIL: cross-tenant update succeeded';
  END IF;
 END;
END $$;

-- A row with a different parent tenant cannot be inserted through composite FK.
DO $$
BEGIN
 BEGIN
  INSERT INTO siteatlas.site_profiles(tenant_id,site_id)
   VALUES('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
          'b2222222-2222-4222-8222-222222222222');
  RAISE EXCEPTION 'FAIL: cross-tenant FK accepted';
 EXCEPTION WHEN foreign_key_violation THEN
  NULL;
 END;
END $$;
ROLLBACK;

-- Tenant B sees B, no A. Local tenant context must never survive commit.
BEGIN;
SET LOCAL ROLE operary_rls_test;
SELECT set_config('app.tenant_id','bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb',true);
DO $$
BEGIN
  IF (SELECT count(*) FROM platform.sites) <> 1 THEN
    RAISE EXCEPTION 'FAIL: incorrect tenant B site visibility';
  END IF;
  IF EXISTS (SELECT 1 FROM platform.sites WHERE site_code='A-01') THEN
    RAISE EXCEPTION 'FAIL: tenant A site leaked';
  END IF;
END $$;
COMMIT;

-- A new transaction without tenant context must deny all rows (no session leakage).
BEGIN;
SET LOCAL ROLE operary_rls_test;
DO $$
BEGIN
  IF (SELECT count(*) FROM platform.sites) <> 0 THEN
    RAISE EXCEPTION 'FAIL: tenant context leaked across transactions';
  END IF;
END $$;
ROLLBACK;

-- Verify SQL append-only trigger for audit history at privileged OWNER level (no silently rewriting).
INSERT INTO platform.audit_events(tenant_id,event_type,entity_kind,entity_id)
VALUES('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','test','site','a1111111-1111-4111-8111-111111111111');
DO $$
BEGIN
 BEGIN
  UPDATE platform.audit_events SET event_type='tampered';
  RAISE EXCEPTION 'FAIL: audit rewrite succeeded';
 EXCEPTION WHEN raise_exception THEN
  IF SQLERRM NOT LIKE 'append-only history table:%' THEN
    RAISE;
  END IF;
 END;
END $$;

-- Remove synthetic fixtures at end only in disposable CI databases.
SELECT 'TENANT_RLS_TESTS_PASSED' AS result;
