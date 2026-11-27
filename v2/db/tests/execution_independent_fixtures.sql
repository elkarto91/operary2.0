-- Synthetic standalone Execution site: intentionally NO SiteAtlas profile.
INSERT INTO platform.sites(tenant_id,id,site_code,display_name,classification)
VALUES('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
 'a7777777-7777-4777-8777-777777777777',
 'EXECUTION-ONLY-POC','Execution-only synthetic facility','synthetic');
DO $$
BEGIN
 IF EXISTS(SELECT 1 FROM siteatlas.site_profiles WHERE site_id='a7777777-7777-4777-8777-777777777777')
 THEN RAISE EXCEPTION 'Execution-only fixture incorrectly depends on SiteAtlas';END IF;
END $$;
