-- Synthetic transactional fixture, safe to run only on a disposable test database.
BEGIN;
INSERT INTO platform.tenants(id,slug,name) VALUES
 ('ce000000-0000-4000-8000-000000000001','canonical-test-a','Canonical Test A'),
 ('ce000000-0000-4000-8000-000000000002','canonical-test-b','Canonical Test B');
INSERT INTO platform.sites(tenant_id,id,site_code,display_name) VALUES
 ('ce000000-0000-4000-8000-000000000001','ce100000-0000-4000-8000-000000000001','S1','Synthetic Site'),
 ('ce000000-0000-4000-8000-000000000002','ce100000-0000-4000-8000-000000000002','S2','Other Site');
INSERT INTO siteatlas.areas(tenant_id,id,site_id,code,name,area_kind)
VALUES('ce000000-0000-4000-8000-000000000001','ce200000-0000-4000-8000-000000000001','ce100000-0000-4000-8000-000000000001','A','Area','line');
INSERT INTO siteatlas.equipment(tenant_id,id,site_id,area_id,equipment_code,display_name,equipment_kind)
VALUES('ce000000-0000-4000-8000-000000000001','ce300000-0000-4000-8000-000000000001','ce100000-0000-4000-8000-000000000001','ce200000-0000-4000-8000-000000000001','P','Pump','pump');
INSERT INTO siteatlas.architecture_nodes(tenant_id,id,site_id,equipment_id,entity_kind,kind,display_name,state)
VALUES('ce000000-0000-4000-8000-000000000001','ce400000-0000-4000-8000-000000000001','ce100000-0000-4000-8000-000000000001','ce300000-0000-4000-8000-000000000001','equipment','physical','Pump','current'),
('ce000000-0000-4000-8000-000000000001','ce400000-0000-4000-8000-000000000002','ce100000-0000-4000-8000-000000000001','ce300000-0000-4000-8000-000000000001','equipment','physical','Pump target','target');
INSERT INTO siteatlas.architecture_edges(tenant_id,id,site_id,from_node_id,to_node_id,relation_type)
VALUES('ce000000-0000-4000-8000-000000000001','ce500000-0000-4000-8000-000000000001','ce100000-0000-4000-8000-000000000001','ce400000-0000-4000-8000-000000000001','ce400000-0000-4000-8000-000000000002','CONNECTS_TO');

SET LOCAL ROLE operary_app;
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM canonical.entities) THEN RAISE EXCEPTION 'no context leaked rows'; END IF;
 END $$;
SELECT set_config('app.tenant_id','ce000000-0000-4000-8000-000000000001',true);
DO $$ BEGIN
 IF (SELECT count(*) FROM canonical.entities)<>3 THEN RAISE EXCEPTION 'legacy entity projection mismatch'; END IF;
 IF (SELECT count(*) FROM canonical.node_aliases WHERE entity_key='equipment:ce300000-0000-4000-8000-000000000001')<>2 THEN RAISE EXCEPTION 'alias/state lost'; END IF;
 IF NOT EXISTS(SELECT 1 FROM canonical.relationships WHERE relationship_key='edge:ce500000-0000-4000-8000-000000000001' AND attributes->>'to_state'='target') THEN RAISE EXCEPTION 'edge identity/state lost'; END IF;
 IF EXISTS(SELECT 1 FROM canonical.relationships r LEFT JOIN canonical.entities a ON (a.tenant_id,a.entity_key)=(r.tenant_id,r.from_key) LEFT JOIN canonical.entities b ON (b.tenant_id,b.entity_key)=(r.tenant_id,r.to_key) WHERE a.entity_key IS NULL OR b.entity_key IS NULL) THEN RAISE EXCEPTION 'orphan relationship'; END IF;
 BEGIN
   PERFORM 1 FROM canonical.import_batches;
   RAISE EXCEPTION 'API role can read staged imports';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
RESET ROLE;
SET LOCAL ROLE operary_reference_importer;
INSERT INTO canonical.import_batches(tenant_id,batch_key,contract_version,digest,source_manifest)
VALUES('ce000000-0000-4000-8000-000000000001','stage',1,repeat('a',64),'{}');
INSERT INTO canonical.reference_sources VALUES('ce000000-0000-4000-8000-000000000001','stage','source','Synthetic','https://example.invalid/test','1','synthetic','test');
INSERT INTO canonical.reference_entities VALUES('ce000000-0000-4000-8000-000000000001','stage','ref:1','equipment','Reference Only','source','1','line 1','{}');
DO $$ BEGIN
 BEGIN
  INSERT INTO canonical.reference_relationships(tenant_id,batch_key,relationship_key,from_key,to_key,relation_type,source_id,source_record_key,source_locator,attributes)
  VALUES('ce000000-0000-4000-8000-000000000001','stage','bad','ref:1','ref:missing','DEPENDS_ON','source','1','line 1','{}');
  RAISE EXCEPTION 'unresolved endpoint inserted';
 EXCEPTION WHEN foreign_key_violation THEN NULL; END;
 BEGIN
  UPDATE canonical.reference_entities SET label='rewrite';
  RAISE EXCEPTION 'immutable import changed';
 EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
SELECT set_config('app.tenant_id','ce000000-0000-4000-8000-000000000002',true);
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM canonical.reference_entities) THEN RAISE EXCEPTION 'cross-tenant import leaked'; END IF;
END $$;
RESET ROLE;
SET LOCAL ROLE operary_app;
SELECT set_config('app.tenant_id','ce000000-0000-4000-8000-000000000001',true);
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM canonical.entities WHERE entity_key='ref:1') THEN RAISE EXCEPTION 'reference promoted into live inventory'; END IF;
END $$;
ROLLBACK;
SELECT 'CANONICAL_SCHEMA_TESTS_PASSED';
