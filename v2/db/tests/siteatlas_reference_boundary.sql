-- Disposable CI only: verify API-created SiteAtlas fixture truth boundaries.
DO $$
DECLARE site_uuid uuid; count_caps int; count_deployments int; count_types int;
BEGIN
 SELECT id INTO site_uuid FROM platform.sites
 WHERE tenant_id='aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa'
 AND site_code='DEMO-SITE-ALPHA-01' AND classification='synthetic';
 IF site_uuid IS NULL THEN RAISE EXCEPTION 'expected synthetic demo site missing'; END IF;
 SELECT count(*) INTO count_caps FROM siteatlas.site_capabilities
 WHERE tenant_id='aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa' AND site_id=site_uuid
 AND verification='candidate';
 IF count_caps<>3 THEN RAISE EXCEPTION 'expected exactly 3 unverified site capabilities, found %',count_caps; END IF;
 SELECT count(*) INTO count_deployments FROM siteatlas.deployments
 WHERE tenant_id='aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa' AND site_id=site_uuid;
 IF count_deployments<>0 THEN RAISE EXCEPTION 'template bootstrap must never fabricate installed technology'; END IF;
 SELECT count(*) INTO count_types FROM siteatlas.site_type_versions
 WHERE tenant_id='aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa' AND status='published';
 IF count_types<>12 THEN RAISE EXCEPTION 'duplicate or missing published types'; END IF;
END $$;
-- Published versions must not mutate in place.
DO $$
BEGIN
 BEGIN
 UPDATE siteatlas.site_type_versions SET expected_technologies='[]'::jsonb
 WHERE tenant_id='aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa' AND version=1;
 RAISE EXCEPTION 'FAIL: published type was mutable';
 EXCEPTION WHEN raise_exception THEN
 IF SQLERRM NOT LIKE 'published site template definition is immutable%' THEN RAISE; END IF;
 END;
END $$;
SELECT 'SITEATLAS_REFERENCE_VS_DEPLOYMENT_TESTS_PASSED';
