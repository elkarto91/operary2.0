-- Disposable CI ONLY: independent tenancy fixtures for eventing integration.
INSERT INTO platform.tenants(id,slug,name) VALUES
('cccccccc-cccc-4ccc-8ccc-cccccccccccc','eventing-c','Synthetic Eventing C'),
('dddddddd-dddd-4ddd-8ddd-dddddddddddd','eventing-d','Synthetic Eventing D'),
('eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee','eventing-e','Synthetic Lease E'),
('ffffffff-ffff-4fff-8fff-ffffffffffff','eventing-f','Synthetic Dead-letter F'),
('77777777-7777-4777-8777-777777777777','eventing-retry','Synthetic Retry G'),
('88888888-8888-4888-8888-888888888888','eventing-reclaim','Synthetic Reclaim H');

-- Ensure the worker NOLOGIN group grants the required SQL permissions while
-- no platform actor, site, execution or SiteAtlas business write rights are delegated.
DO $$
BEGIN
 IF EXISTS (
  SELECT 1 FROM information_schema.role_table_grants
  WHERE grantee='operary_worker' AND privilege_type IN ('INSERT','UPDATE','DELETE')
    AND table_schema IN ('execution','siteatlas')
 ) THEN
  RAISE EXCEPTION 'FAIL: worker has direct business-domain write grants';
 END IF;
END $$;
