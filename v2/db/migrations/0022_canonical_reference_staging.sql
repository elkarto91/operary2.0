-- Isolated, immutable reference import. Never auto-promotes a source claim into installed estate.
CREATE TABLE canonical.import_batches (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 batch_key text NOT NULL CHECK(length(batch_key) BETWEEN 1 AND 128),
 contract_version integer NOT NULL CHECK(contract_version=1),
 digest text NOT NULL CHECK(digest ~ '^[0-9a-f]{64}$'),
 source_manifest jsonb NOT NULL CHECK(jsonb_typeof(source_manifest)='object'),
 received_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,batch_key)
);
CREATE TABLE canonical.reference_sources (
 tenant_id uuid NOT NULL,batch_key text NOT NULL,source_id text NOT NULL,
 title text NOT NULL,url text NOT NULL,revision text NOT NULL,license text NOT NULL,attribution text NOT NULL,
 PRIMARY KEY(tenant_id,batch_key,source_id),
 FOREIGN KEY(tenant_id,batch_key) REFERENCES canonical.import_batches(tenant_id,batch_key)
);
CREATE TABLE canonical.reference_entities (
 tenant_id uuid NOT NULL, batch_key text NOT NULL,
 entity_key text NOT NULL CHECK(length(entity_key) BETWEEN 1 AND 512),
 entity_type text NOT NULL CHECK(entity_type ~ '^[a-z][a-z0-9_]{0,63}$'),
 label text NOT NULL CHECK(length(btrim(label)) BETWEEN 1 AND 512),
 source_id text NOT NULL CHECK(length(source_id)>0),
 source_record_key text NOT NULL CHECK(length(source_record_key)>0),
 source_locator text NOT NULL CHECK(length(source_locator)>0),
 attributes jsonb NOT NULL CHECK(jsonb_typeof(attributes)='object'),
 PRIMARY KEY(tenant_id,batch_key,entity_key),
 FOREIGN KEY(tenant_id,batch_key,source_id) REFERENCES canonical.reference_sources(tenant_id,batch_key,source_id)
);
CREATE TABLE canonical.reference_relationships (
 tenant_id uuid NOT NULL,batch_key text NOT NULL,
 relationship_key text NOT NULL CHECK(length(relationship_key) BETWEEN 1 AND 512),
 from_key text NOT NULL,to_key text NOT NULL,
 relation_type text NOT NULL CHECK(relation_type ~ '^[A-Z][A-Z0-9_]{0,63}$'),
 source_id text NOT NULL CHECK(length(source_id)>0),
 source_record_key text NOT NULL CHECK(length(source_record_key)>0),
 source_locator text NOT NULL CHECK(length(source_locator)>0),
 purpose text, protocol text, payload text, frequency text, owner_ref text,
 valid_from timestamptz,valid_until timestamptz,
 attributes jsonb NOT NULL CHECK(jsonb_typeof(attributes)='object'),
 PRIMARY KEY(tenant_id,batch_key,relationship_key),
 FOREIGN KEY(tenant_id,batch_key,source_id) REFERENCES canonical.reference_sources(tenant_id,batch_key,source_id),
 FOREIGN KEY(tenant_id,batch_key,from_key) REFERENCES canonical.reference_entities(tenant_id,batch_key,entity_key),
 FOREIGN KEY(tenant_id,batch_key,to_key) REFERENCES canonical.reference_entities(tenant_id,batch_key,entity_key),
 CHECK(from_key<>to_key),
 CHECK(valid_until IS NULL OR valid_from IS NULL OR valid_until>valid_from)
);
CREATE INDEX reference_relationships_from ON canonical.reference_relationships(tenant_id,batch_key,from_key);
CREATE INDEX reference_relationships_to ON canonical.reference_relationships(tenant_id,batch_key,to_key);
DO $$ DECLARE t text; BEGIN
 FOREACH t IN ARRAY ARRAY['import_batches','reference_sources','reference_entities','reference_relationships'] LOOP
  EXECUTE format('ALTER TABLE canonical.%I ENABLE ROW LEVEL SECURITY',t);
  EXECUTE format('ALTER TABLE canonical.%I FORCE ROW LEVEL SECURITY',t);
  EXECUTE format('CREATE POLICY tenant_isolation ON canonical.%I USING(tenant_id=platform.current_tenant_id()) WITH CHECK(tenant_id=platform.current_tenant_id())',t);
  EXECUTE format('CREATE TRIGGER immutable_history BEFORE UPDATE OR DELETE ON canonical.%I FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation()',t);
 END LOOP;
END $$;
-- Explicitly provision a separate trusted import login; ordinary API role cannot stage or read reference imports.
DO $$ BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='operary_reference_importer') THEN
  CREATE ROLE operary_reference_importer NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
 END IF;
END $$;
GRANT USAGE ON SCHEMA canonical,platform TO operary_reference_importer;
GRANT EXECUTE ON FUNCTION platform.current_tenant_id() TO operary_reference_importer;
GRANT SELECT,INSERT ON canonical.import_batches,canonical.reference_sources,canonical.reference_entities,canonical.reference_relationships TO operary_reference_importer;
