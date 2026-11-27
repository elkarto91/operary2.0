-- 0016 Phase 16: independent verification decisions and mock external obligations.
CREATE TABLE execution.verification_decisions (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 case_id uuid NOT NULL,
 site_id uuid NOT NULL,
 reviewer_id uuid NOT NULL,
 action text NOT NULL CHECK(action IN ('approve','reject')),
 policy_version text NOT NULL,
 reason text NOT NULL CHECK(length(reason) BETWEEN 5 AND 1000),
 case_version integer NOT NULL CHECK(case_version>0),
 decided_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 UNIQUE(tenant_id,case_id,case_version),
 FOREIGN KEY(tenant_id,case_id,site_id) REFERENCES execution.resolution_cases(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,reviewer_id) REFERENCES platform.actors(tenant_id,id)
);
CREATE TRIGGER verify_decisions_immutable BEFORE UPDATE OR DELETE ON execution.verification_decisions FOR EACH ROW
 EXECUTE FUNCTION platform.reject_history_mutation();
ALTER TABLE execution.verification_decisions ENABLE ROW LEVEL SECURITY;
ALTER TABLE execution.verification_decisions FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON execution.verification_decisions
 USING(tenant_id=platform.current_tenant_id()) WITH CHECK(tenant_id=platform.current_tenant_id());
GRANT SELECT,INSERT ON execution.verification_decisions TO operary_app;
GRANT SELECT,INSERT,UPDATE ON execution.external_obligations TO operary_app;
GRANT SELECT,INSERT ON execution.evidence_revisions TO operary_app;
-- Existing external records may be untrusted and null-observed; service policy blocks closure.
CREATE INDEX exec_obligation_pending ON execution.external_obligations(tenant_id,case_id,status);
