-- 0010: SiteAtlas source evidence batches, immutable assertions and steward decisions.
-- Phase 11 manages assertions ABOUT existing graph relationships, not equipment truth.
-- Data in this slice is synthetic/candidate only; "accepted" != externally verified.
ALTER TABLE siteatlas.architecture_edges
 ADD CONSTRAINT evidence_edge_site_unique UNIQUE (tenant_id,id,site_id);

CREATE TABLE siteatlas.evidence_batches (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid NOT NULL,
 source_key text NOT NULL CHECK(length(source_key) BETWEEN 2 AND 128),
 batch_key text NOT NULL CHECK(length(batch_key) BETWEEN 2 AND 128),
 payload_sha256 char(64) NOT NULL,
 source_class text NOT NULL DEFAULT 'synthetic'
   CHECK(source_class IN ('synthetic','unverified','historical')),
 created_by uuid NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 UNIQUE(tenant_id,source_key,batch_key),
 UNIQUE(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,created_by) REFERENCES platform.actors(tenant_id,id)
);
CREATE TABLE siteatlas.relationship_assertions (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid NOT NULL,
 edge_id uuid NOT NULL,
 batch_id uuid NOT NULL,
 source_record_key text NOT NULL CHECK(length(source_record_key) BETWEEN 2 AND 128),
 field_name text NOT NULL CHECK(field_name IN('criticality','owner','interface_protocol')),
 field_value text NOT NULL CHECK(length(field_value) BETWEEN 1 AND 160),
 source_recorded_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 UNIQUE(tenant_id,id,site_id,edge_id,field_name),
 UNIQUE(tenant_id,batch_id,source_record_key,field_name),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,edge_id,site_id) REFERENCES siteatlas.architecture_edges(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,batch_id,site_id) REFERENCES siteatlas.evidence_batches(tenant_id,id,site_id)
);
CREATE TABLE siteatlas.relationship_review_state (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 site_id uuid NOT NULL,
 edge_id uuid NOT NULL,
 field_name text NOT NULL CHECK(field_name IN('criticality','owner','interface_protocol')),
 revision integer NOT NULL DEFAULT 0 CHECK(revision>=0),
 accepted_assertion_id uuid,
 PRIMARY KEY(tenant_id,edge_id,field_name),
 FOREIGN KEY(tenant_id,edge_id,site_id) REFERENCES siteatlas.architecture_edges(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,accepted_assertion_id,site_id,edge_id,field_name)
 REFERENCES siteatlas.relationship_assertions(tenant_id,id,site_id,edge_id,field_name)
);
CREATE TABLE siteatlas.relationship_review_decisions (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid NOT NULL,
 edge_id uuid NOT NULL,
 assertion_id uuid NOT NULL,
 field_name text NOT NULL,
 revision integer NOT NULL CHECK(revision>0),
 action text NOT NULL CHECK(action IN('accept','reject')),
 actor_id uuid NOT NULL,
 reason text NOT NULL CHECK(length(reason) BETWEEN 3 AND 500),
 decided_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 UNIQUE(tenant_id,edge_id,field_name,revision),
 FOREIGN KEY(tenant_id,assertion_id,site_id,edge_id,field_name)
 REFERENCES siteatlas.relationship_assertions(tenant_id,id,site_id,edge_id,field_name),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES platform.actors(tenant_id,id)
);
CREATE TRIGGER evidence_batch_immutable BEFORE UPDATE OR DELETE ON siteatlas.evidence_batches
 FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation();
CREATE TRIGGER relationship_assertion_immutable BEFORE UPDATE OR DELETE ON siteatlas.relationship_assertions
 FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation();
CREATE TRIGGER relationship_decision_immutable BEFORE UPDATE OR DELETE ON siteatlas.relationship_review_decisions
 FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation();

DO $$
DECLARE t text;
BEGIN
 FOREACH t IN ARRAY ARRAY['evidence_batches','relationship_assertions','relationship_review_state',
  'relationship_review_decisions'] LOOP
  EXECUTE format('ALTER TABLE siteatlas.%I ENABLE ROW LEVEL SECURITY',t);
  EXECUTE format('ALTER TABLE siteatlas.%I FORCE ROW LEVEL SECURITY',t);
  EXECUTE format('CREATE POLICY tenant_isolation ON siteatlas.%I USING(tenant_id=platform.current_tenant_id()) WITH CHECK(tenant_id=platform.current_tenant_id())',t);
 END LOOP;
END $$;
GRANT SELECT,INSERT ON siteatlas.evidence_batches,siteatlas.relationship_assertions,
 siteatlas.relationship_review_decisions TO operary_app;
GRANT SELECT,INSERT,UPDATE ON siteatlas.relationship_review_state TO operary_app;
CREATE INDEX relationship_assertion_queue_idx ON siteatlas.relationship_assertions(tenant_id,site_id,created_at);
CREATE INDEX relationship_decisions_assertion_idx ON siteatlas.relationship_review_decisions(tenant_id,assertion_id,decided_at);
