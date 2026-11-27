-- 0015 Phase 15: accountable synthetic Execution work, handovers and case transitions.
-- This is business workflow only: there is no plant control authority.
ALTER TABLE execution.work_items ADD COLUMN site_id uuid, ADD COLUMN created_by uuid,
 ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
 ADD COLUMN completed_by uuid,
 ADD CONSTRAINT execution_work_case_site_fk
 FOREIGN KEY(tenant_id,case_id,site_id) REFERENCES execution.resolution_cases(tenant_id,id,site_id),
 ADD CONSTRAINT execution_work_creator_fk FOREIGN KEY(tenant_id,created_by) REFERENCES platform.actors(tenant_id,id),
 ADD CONSTRAINT execution_work_completer_fk FOREIGN KEY(tenant_id,completed_by) REFERENCES platform.actors(tenant_id,id);
ALTER TABLE execution.work_items ADD CONSTRAINT execution_work_site_unique UNIQUE(tenant_id,id,site_id,case_id);
UPDATE execution.work_items w SET site_id=c.site_id FROM execution.resolution_cases c
 WHERE c.tenant_id=w.tenant_id AND c.id=w.case_id AND w.site_id IS NULL;
ALTER TABLE execution.work_items ALTER COLUMN site_id SET NOT NULL;
ALTER TABLE execution.handover_records ADD COLUMN site_id uuid,
 ADD COLUMN case_note text,
 ADD CONSTRAINT execution_handover_case_site_fk
 FOREIGN KEY(tenant_id,case_id,site_id) REFERENCES execution.resolution_cases(tenant_id,id,site_id);
UPDATE execution.handover_records h SET site_id=c.site_id FROM execution.resolution_cases c
 WHERE c.tenant_id=h.tenant_id AND c.id=h.case_id AND h.site_id IS NULL;
ALTER TABLE execution.handover_records ALTER COLUMN site_id SET NOT NULL;
CREATE TABLE execution.case_notes(
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 case_id uuid NOT NULL,
 site_id uuid NOT NULL,
 actor_id uuid NOT NULL,
 note_kind text NOT NULL CHECK(note_kind IN ('progress','escalation','investigation')),
 body text NOT NULL CHECK(length(body) BETWEEN 3 AND 1500),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,case_id,site_id) REFERENCES execution.resolution_cases(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES platform.actors(tenant_id,id)
);
CREATE TRIGGER execution_case_notes_append_only BEFORE UPDATE OR DELETE ON execution.case_notes FOR EACH ROW
 EXECUTE FUNCTION platform.reject_history_mutation();
ALTER TABLE execution.case_notes ENABLE ROW LEVEL SECURITY;
ALTER TABLE execution.case_notes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON execution.case_notes USING(tenant_id=platform.current_tenant_id())
 WITH CHECK(tenant_id=platform.current_tenant_id());
GRANT SELECT,INSERT ON execution.case_notes TO operary_app;
GRANT SELECT,INSERT,UPDATE ON execution.work_items,execution.shifts,execution.handover_records TO operary_app;
GRANT UPDATE ON execution.resolution_cases TO operary_app;
GRANT SELECT,INSERT ON execution.case_transitions,execution.evidence_revisions TO operary_app;
