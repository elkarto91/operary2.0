-- Tenant-admin explorer: reference records remain immutable and isolated.
-- Owner-security projections deliberately use both an explicit tenant predicate
-- and SECURITY BARRIER, even if the migration owner can bypass base-table RLS.
-- The trusted API runtime receives SELECT on projections only; no direct stage privileges.
CREATE VIEW canonical.explorer_batches WITH (security_barrier=true) AS
SELECT tenant_id,batch_key,contract_version,digest,received_at,
       source_manifest->>'classification' AS manifest_classification,
       source_manifest->'files'->'entities.jsonl'->>'rows' AS expected_entities,
       source_manifest->'files'->'relationships.jsonl'->>'rows' AS expected_relationships,
       source_manifest->'files'->'entities.jsonl'->>'sha256' AS entities_sha256,
       source_manifest->'files'->'relationships.jsonl'->>'sha256' AS relationships_sha256
FROM canonical.import_batches WHERE tenant_id=platform.current_tenant_id();

CREATE VIEW canonical.explorer_sources WITH (security_barrier=true) AS
SELECT tenant_id,batch_key,source_id,title,url,revision,license,attribution
FROM canonical.reference_sources WHERE tenant_id=platform.current_tenant_id();

-- Record list queries need only identity and lineage; large JSON attributes are
-- explicitly omitted rather than truncated into purported valid reference values.
CREATE VIEW canonical.explorer_records WITH (security_barrier=true) AS
SELECT tenant_id,batch_key,'entity'::text AS kind,entity_key AS record_key,entity_type AS record_type,label,
       source_id,source_record_key,source_locator,
       CASE WHEN octet_length(attributes::text)<=32768 THEN attributes ELSE NULL END AS attributes,
       octet_length(attributes::text)>32768 AS attributes_omitted,
       NULL::text AS from_key,NULL::text AS to_key,NULL::text AS purpose,NULL::text AS protocol,
       NULL::text AS payload,NULL::text AS frequency,NULL::text AS owner_ref,
       NULL::timestamptz AS valid_from,NULL::timestamptz AS valid_until
FROM canonical.reference_entities WHERE tenant_id=platform.current_tenant_id()
UNION ALL
SELECT tenant_id,batch_key,'relationship',relationship_key,relation_type,relation_type,
       source_id,source_record_key,source_locator,
       CASE WHEN octet_length(attributes::text)<=32768 THEN attributes ELSE NULL END,
       octet_length(attributes::text)>32768,
       from_key,to_key,purpose,protocol,payload,frequency,owner_ref,valid_from,valid_until
FROM canonical.reference_relationships WHERE tenant_id=platform.current_tenant_id();

GRANT SELECT ON canonical.explorer_batches,canonical.explorer_sources,canonical.explorer_records TO operary_app;

CREATE TABLE canonical.reference_review_receipts (
 tenant_id uuid NOT NULL,
 batch_key text NOT NULL,
 revision integer NOT NULL CHECK(revision>0),
 receipt_id uuid NOT NULL DEFAULT gen_random_uuid(),
 reviewer_id uuid NOT NULL,
 action text NOT NULL CHECK(action IN ('acknowledge_reference','flag_for_correction')),
 reason text NOT NULL CHECK(length(btrim(reason)) BETWEEN 5 AND 1000),
 recorded_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,batch_key,revision),
 UNIQUE(tenant_id,receipt_id),
 FOREIGN KEY(tenant_id,batch_key) REFERENCES canonical.import_batches(tenant_id,batch_key),
 FOREIGN KEY(tenant_id,reviewer_id) REFERENCES platform.actors(tenant_id,id)
);
ALTER TABLE canonical.reference_review_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE canonical.reference_review_receipts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON canonical.reference_review_receipts
 USING(tenant_id=platform.current_tenant_id()) WITH CHECK(tenant_id=platform.current_tenant_id());
CREATE TRIGGER immutable_history BEFORE UPDATE OR DELETE ON canonical.reference_review_receipts
 FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation();
GRANT SELECT,INSERT ON canonical.reference_review_receipts TO operary_app;
-- Review receipts are administrative acknowledgement of a source batch only.
-- No write to live identity, evidence, deployment, cases, or release authority.
