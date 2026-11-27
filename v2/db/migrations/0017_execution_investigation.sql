-- 0017 Phase 17: investigation hypotheses, replay inspection and case trend analysis.
-- No AI-generated causality is elevated to fact by this schema.
CREATE TABLE execution.investigation_entries (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 case_id uuid NOT NULL,
 site_id uuid NOT NULL,
 actor_id uuid NOT NULL,
 hypothesis text NOT NULL CHECK(length(hypothesis) BETWEEN 5 AND 1500),
 evidence_ref text,
 outcome text NOT NULL DEFAULT 'UNCONFIRMED' CHECK(outcome IN ('UNCONFIRMED','SUPPORTED','DISPROVED')),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,case_id,site_id) REFERENCES execution.resolution_cases(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES platform.actors(tenant_id,id)
);
CREATE TABLE execution.replay_reviews (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 case_id uuid NOT NULL,
 site_id uuid NOT NULL,
 actor_id uuid NOT NULL,
 event_id uuid NOT NULL,
 review_reason text NOT NULL CHECK(length(review_reason) BETWEEN 5 AND 500),
 event_qualification text NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,case_id,site_id) REFERENCES execution.resolution_cases(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,event_id,site_id) REFERENCES execution.source_events(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES platform.actors(tenant_id,id)
);
CREATE TRIGGER investigations_immutable BEFORE UPDATE OR DELETE ON execution.investigation_entries
 FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation();
CREATE TRIGGER replay_reviews_immutable BEFORE UPDATE OR DELETE ON execution.replay_reviews
 FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation();
DO $$
DECLARE tbl text;
BEGIN
 FOREACH tbl IN ARRAY ARRAY['investigation_entries','replay_reviews'] LOOP
   EXECUTE format('ALTER TABLE execution.%I ENABLE ROW LEVEL SECURITY',tbl);
   EXECUTE format('ALTER TABLE execution.%I FORCE ROW LEVEL SECURITY',tbl);
   EXECUTE format('CREATE POLICY tenant_isolation ON execution.%I USING(tenant_id=platform.current_tenant_id()) WITH CHECK(tenant_id=platform.current_tenant_id())',tbl);
 END LOOP;
END $$;
GRANT SELECT,INSERT ON execution.investigation_entries,execution.replay_reviews TO operary_app;
CREATE INDEX execution_investigations_case_idx ON execution.investigation_entries(tenant_id,case_id,created_at);
CREATE INDEX execution_replay_case_idx ON execution.replay_reviews(tenant_id,case_id,recorded_at);
