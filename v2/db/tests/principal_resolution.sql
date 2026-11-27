-- PR-03 identity mapping tests (disposable CI only, migration owner).
\set ON_ERROR_STOP on
INSERT INTO platform.actors(tenant_id,id,issuer,external_subject,display_name)
VALUES
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','a3333333-3333-4333-8333-333333333333','https://identity.example.test/','operator-A','Synthetic Operator A'),
 ('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','b4444444-4444-4444-8444-444444444444','https://identity.example.test/','operator-B','Synthetic Operator B');
INSERT INTO platform.memberships(tenant_id,actor_id,role_code) VALUES
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','a3333333-3333-4333-8333-333333333333','tenant_admin'),
 ('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','b4444444-4444-4444-8444-444444444444','site_admin');
INSERT INTO platform.site_grants(tenant_id,actor_id,site_id,role_code) VALUES
 ('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','b4444444-4444-4444-8444-444444444444','b2222222-2222-4222-8222-222222222222','site_admin');

-- The runtime role has no access to the actors table, avoiding arbitrary user enumeration.
BEGIN;
SET LOCAL ROLE operary_app;
DO $$
BEGIN
 IF (SELECT count(*) FROM platform.resolve_actor('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','https://identity.example.test/','operator-A')) <> 1 THEN
   RAISE EXCEPTION 'FAIL: A not resolved';
 END IF;
 IF (SELECT count(*) FROM platform.resolve_actor('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','https://identity.example.test/','operator-A')) <> 0 THEN
   RAISE EXCEPTION 'FAIL: actor A escalated to B';
 END IF;
 IF (SELECT count(*) FROM platform.resolve_actor('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','https://evil.example/','operator-A')) <> 0 THEN
   RAISE EXCEPTION 'FAIL: wrong issuer accepted';
 END IF;
END $$;
-- Explicit tenant context is still required for regular reads.
SELECT set_config('app.tenant_id','bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb',true);
DO $$
BEGIN
 IF (SELECT count(*) FROM platform.sites) <> 1 THEN
    RAISE EXCEPTION 'FAIL: tenant-scoped runtime role denied B site';
 END IF;
 IF EXISTS(SELECT 1 FROM platform.sites WHERE site_code='A-01') THEN
    RAISE EXCEPTION 'FAIL: runtime role read tenant A from B';
 END IF;
END $$;
ROLLBACK;
SELECT 'ACTOR_RESOLVER_TESTS_PASSED';
