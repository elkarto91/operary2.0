-- Disposable fixture only. Run after tenant_isolation.sql and siteatlas_fixtures.sql.
INSERT INTO canonical.import_batches(tenant_id,batch_key,contract_version,digest,source_manifest)
VALUES
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','explorer-v1',1,repeat('a',64),'{"classification":"REFERENCE_ONLY","files":{"entities.jsonl":{"rows":3,"sha256":"synthetic"},"relationships.jsonl":{"rows":1,"sha256":"synthetic"}}}'),
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','explorer-v2',1,repeat('b',64),'{"classification":"REFERENCE_ONLY","files":{"entities.jsonl":{"rows":2},"relationships.jsonl":{"rows":0}}}'),
 ('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','explorer-other-tenant',1,repeat('c',64),'{"classification":"REFERENCE_ONLY"}');
INSERT INTO canonical.reference_sources VALUES
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','explorer-v1','synthetic-source','Synthetic reference','https://example.invalid/source','v1','synthetic','No real data'),
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','explorer-v2','synthetic-source','Synthetic reference','https://example.invalid/source','v2','synthetic','No real data'),
 ('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','explorer-other-tenant','synthetic-source','Synthetic other tenant','https://example.invalid/source','v1','synthetic','No real data');
INSERT INTO canonical.reference_entities VALUES
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','explorer-v1','ref:one','equipment','Synthetic reference motor','synthetic-source','record-1','fixture:1','{"revision":"v1"}'),
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','explorer-v1','ref:two','equipment','Shared label','synthetic-source','record-2','fixture:2','{}'),
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','explorer-v1','ref:large','equipment','Large reference','synthetic-source','record-3','fixture:3',jsonb_build_object('large',repeat('x',40000))),
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','explorer-v2','ref:one','equipment','Synthetic reference motor changed','synthetic-source','record-1','fixture:1','{"revision":"v2"}'),
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','explorer-v2','ref:two','equipment','Shared label','synthetic-source','different-source-key','fixture:2','{}'),
 ('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','explorer-other-tenant','ref:other','equipment','Other tenant reference','synthetic-source','record-1','fixture:1','{}');
INSERT INTO canonical.reference_relationships(tenant_id,batch_key,relationship_key,from_key,to_key,relation_type,source_id,source_record_key,source_locator,attributes)
VALUES ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','explorer-v1','ref:link','ref:one','ref:two','CONNECTS_TO','synthetic-source','link-1','fixture:4','{}');

-- The app role has scoped read projections, not the raw imported tables.
BEGIN;
SET LOCAL ROLE operary_app;
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM canonical.explorer_batches) OR EXISTS(SELECT 1 FROM canonical.explorer_sources) OR EXISTS(SELECT 1 FROM canonical.explorer_records) THEN
  RAISE EXCEPTION 'explorer no-context leakage';
 END IF;
END $$;
SELECT set_config('app.tenant_id','aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',true);
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM canonical.explorer_records WHERE batch_key='explorer-other-tenant') OR EXISTS(SELECT 1 FROM canonical.explorer_sources WHERE batch_key='explorer-other-tenant') OR EXISTS(SELECT 1 FROM canonical.explorer_batches WHERE batch_key='explorer-other-tenant') THEN RAISE EXCEPTION 'cross-tenant explorer leaked'; END IF;
 IF NOT EXISTS(SELECT 1 FROM canonical.explorer_records WHERE record_key='ref:large' AND attributes_omitted AND attributes IS NULL) THEN RAISE EXCEPTION 'unbounded attributes'; END IF;
 BEGIN PERFORM 1 FROM canonical.import_batches; RAISE EXCEPTION 'base table exposed'; EXCEPTION WHEN insufficient_privilege THEN NULL; END;
 BEGIN UPDATE canonical.reference_entities SET label='illegal'; RAISE EXCEPTION 'raw stage mutation'; EXCEPTION WHEN insufficient_privilege THEN NULL; END;
 BEGIN UPDATE canonical.explorer_sources SET title='illegal'; RAISE EXCEPTION 'projection mutation'; EXCEPTION WHEN insufficient_privilege THEN NULL; END;
END $$;
ROLLBACK;
