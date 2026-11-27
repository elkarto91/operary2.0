-- 0011: Phase 12 governed change-impact proposals, immutable assessment snapshots.
-- Assessments describe bounded synthetic graph evidence; they never authorise OT changes.
CREATE TABLE siteatlas.change_proposals(
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid NOT NULL,
 root_node_id uuid NOT NULL,
 title text NOT NULL CHECK(length(title) BETWEEN 3 AND 160),
 rationale text NOT NULL CHECK(length(rationale) BETWEEN 5 AND 1000),
 requested_by uuid NOT NULL,
 status text NOT NULL DEFAULT 'DRAFT' CHECK(status IN ('DRAFT','ASSESSMENT_RECORDED','WITHDRAWN')),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 UNIQUE(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,root_node_id,site_id)
 REFERENCES siteatlas.architecture_nodes(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,requested_by) REFERENCES platform.actors(tenant_id,id)
);
CREATE TABLE siteatlas.impact_assessments(
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid NOT NULL,
 proposal_id uuid NOT NULL,
 assessment_revision integer NOT NULL CHECK(assessment_revision>0),
 direction text NOT NULL CHECK(direction IN ('upstream','downstream')),
 depth integer NOT NULL CHECK(depth BETWEEN 1 AND 4),
 graph_snapshot jsonb NOT NULL CHECK(jsonb_typeof(graph_snapshot)='object'),
 incomplete boolean NOT NULL,
 assessed_by uuid NOT NULL,
 assessed_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 UNIQUE(tenant_id,proposal_id,assessment_revision),
 FOREIGN KEY(tenant_id,proposal_id,site_id) REFERENCES siteatlas.change_proposals(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,assessed_by) REFERENCES platform.actors(tenant_id,id)
);
CREATE TRIGGER impact_assessment_immutable BEFORE UPDATE OR DELETE ON siteatlas.impact_assessments
 FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation();
DO $$
DECLARE t text;
BEGIN
 FOREACH t IN ARRAY ARRAY['change_proposals','impact_assessments'] LOOP
  EXECUTE format('ALTER TABLE siteatlas.%I ENABLE ROW LEVEL SECURITY',t);
  EXECUTE format('ALTER TABLE siteatlas.%I FORCE ROW LEVEL SECURITY',t);
  EXECUTE format('CREATE POLICY tenant_isolation ON siteatlas.%I USING(tenant_id=platform.current_tenant_id()) WITH CHECK(tenant_id=platform.current_tenant_id())',t);
 END LOOP;
END $$;
GRANT SELECT,INSERT,UPDATE ON siteatlas.change_proposals TO operary_app;
GRANT SELECT,INSERT ON siteatlas.impact_assessments TO operary_app;
