-- 0013 Phase 14: synthetic Execution intake only.
-- Enterprise API is NOT a live OT event ingress and creates no control instructions.
GRANT USAGE ON SCHEMA execution TO operary_app;
GRANT SELECT,INSERT ON platform.inbox_messages TO operary_app;
GRANT SELECT,INSERT ON execution.source_events,execution.resolution_cases,execution.case_event_links TO operary_app;
-- Prevent cross-site case-event linking even if a future application path is buggy.
ALTER TABLE execution.source_events
 ADD CONSTRAINT source_event_tenant_id_site_unique UNIQUE(tenant_id,id,site_id);
ALTER TABLE execution.resolution_cases
 ADD CONSTRAINT case_tenant_id_site_unique UNIQUE(tenant_id,id,site_id);
ALTER TABLE execution.case_event_links
 ADD COLUMN site_id uuid,
 ADD CONSTRAINT case_link_case_same_site FOREIGN KEY(tenant_id,case_id,site_id)
 REFERENCES execution.resolution_cases(tenant_id,id,site_id),
 ADD CONSTRAINT case_link_event_same_site FOREIGN KEY(tenant_id,event_id,site_id)
 REFERENCES execution.source_events(tenant_id,id,site_id);
CREATE INDEX exec_source_by_site_received ON execution.source_events(tenant_id,site_id,received_at);
