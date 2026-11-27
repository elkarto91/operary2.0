-- 0019: preserve every mock CMMS/QMS observation independently of its current projection.
-- No real external connector is authorized by this migration.
ALTER TABLE execution.external_obligations
 ADD CONSTRAINT external_obligations_case_identity UNIQUE(tenant_id,id,case_id);
CREATE TABLE execution.obligation_observations(
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 case_id uuid NOT NULL,
 obligation_id uuid NOT NULL,
 actor_id uuid NOT NULL,
 status text NOT NULL CHECK(status IN('SATISFIED','REJECTED','UNKNOWN')),
 source_version text NOT NULL CHECK(length(source_version) BETWEEN 3 AND 128),
 recorded_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,obligation_id,case_id)
   REFERENCES execution.external_obligations(tenant_id,id,case_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES platform.actors(tenant_id,id)
);
CREATE TRIGGER obligation_observations_immutable
 BEFORE UPDATE OR DELETE ON execution.obligation_observations
 FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation();
ALTER TABLE execution.obligation_observations ENABLE ROW LEVEL SECURITY;
ALTER TABLE execution.obligation_observations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON execution.obligation_observations
 USING(tenant_id=platform.current_tenant_id())
 WITH CHECK(tenant_id=platform.current_tenant_id());
GRANT SELECT,INSERT ON execution.obligation_observations TO operary_app;
CREATE INDEX obligation_observations_case_idx ON execution.obligation_observations(tenant_id,case_id,recorded_at);
