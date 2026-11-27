-- 0003: Execution domain; database is not itself a complete workflow policy engine.
CREATE TABLE execution.source_events (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid NOT NULL,
 inbox_message_id uuid NOT NULL,
 source_key text NOT NULL,external_event_id text NOT NULL,
 equipment_ref text,condition_code text NOT NULL,
 occurred_at timestamptz NOT NULL,received_at timestamptz NOT NULL DEFAULT now(),
 payload_ref text,qualification text NOT NULL DEFAULT 'pending'
   CHECK(qualification IN ('pending','accepted','rejected','suppressed')),
 PRIMARY KEY(tenant_id,id),
 UNIQUE(tenant_id,source_key,external_event_id),
 UNIQUE(tenant_id,inbox_message_id),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,inbox_message_id) REFERENCES platform.inbox_messages(tenant_id,id)
);
CREATE TABLE execution.resolution_cases (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid NOT NULL,
 case_number bigint GENERATED ALWAYS AS IDENTITY,
 correlation_key text NOT NULL,
 title text NOT NULL,
 state text NOT NULL DEFAULT 'NEW' CHECK(state IN
  ('NEW','QUALIFIED','ASSIGNED','IN_PROGRESS','AWAITING_VERIFICATION',
   'VERIFIED','CLOSED','REOPENED','CANCELLED')),
 version integer NOT NULL DEFAULT 1 CHECK(version > 0),
 opened_at timestamptz NOT NULL DEFAULT now(),
 closed_at timestamptz,
 assigned_actor_id uuid,
 verification_policy_version text,
 PRIMARY KEY(tenant_id,id),
 UNIQUE(tenant_id,case_number),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,assigned_actor_id) REFERENCES platform.actors(tenant_id,id),
 CHECK(closed_at IS NULL OR state IN ('CLOSED','REOPENED'))
);
CREATE INDEX idx_cases_site_state ON execution.resolution_cases(tenant_id,site_id,state,opened_at);
CREATE UNIQUE INDEX idx_cases_open_correlation ON execution.resolution_cases
 (tenant_id,site_id,correlation_key) WHERE state NOT IN ('CLOSED','CANCELLED');
CREATE TABLE execution.case_event_links (
 tenant_id uuid NOT NULL,case_id uuid NOT NULL,event_id uuid NOT NULL,
 linked_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,case_id,event_id),
 FOREIGN KEY(tenant_id,case_id) REFERENCES execution.resolution_cases(tenant_id,id),
 FOREIGN KEY(tenant_id,event_id) REFERENCES execution.source_events(tenant_id,id)
);
CREATE TABLE execution.work_items (
 tenant_id uuid NOT NULL,id uuid NOT NULL DEFAULT gen_random_uuid(),
 case_id uuid NOT NULL,
 type text NOT NULL DEFAULT 'inspection',status text NOT NULL DEFAULT 'OPEN'
   CHECK(status IN ('OPEN','ASSIGNED','IN_PROGRESS','BLOCKED','DONE','CANCELLED')),
 title text NOT NULL,assigned_actor_id uuid,
 accepted_at timestamptz,completed_at timestamptz,
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,case_id) REFERENCES execution.resolution_cases(tenant_id,id),
 FOREIGN KEY(tenant_id,assigned_actor_id) REFERENCES platform.actors(tenant_id,id)
);
CREATE TABLE execution.shifts (
 tenant_id uuid NOT NULL,id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid NOT NULL,shift_label text NOT NULL,
 starts_at timestamptz NOT NULL,ends_at timestamptz NOT NULL,
 supervisor_id uuid,
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,supervisor_id) REFERENCES platform.actors(tenant_id,id),
 CHECK(ends_at > starts_at)
);
CREATE TABLE execution.handover_records (
 tenant_id uuid NOT NULL,id uuid NOT NULL DEFAULT gen_random_uuid(),
 case_id uuid NOT NULL,from_shift_id uuid NOT NULL,to_shift_id uuid NOT NULL,
 outgoing_actor_id uuid,incoming_actor_id uuid,
 status text NOT NULL DEFAULT 'PENDING' CHECK(status IN ('PENDING','ACCEPTED','REJECTED','ESCALATED')),
 created_at timestamptz NOT NULL DEFAULT now(),accepted_at timestamptz,
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,case_id) REFERENCES execution.resolution_cases(tenant_id,id),
 FOREIGN KEY(tenant_id,from_shift_id) REFERENCES execution.shifts(tenant_id,id),
 FOREIGN KEY(tenant_id,to_shift_id) REFERENCES execution.shifts(tenant_id,id),
 FOREIGN KEY(tenant_id,outgoing_actor_id) REFERENCES platform.actors(tenant_id,id),
 FOREIGN KEY(tenant_id,incoming_actor_id) REFERENCES platform.actors(tenant_id,id),
 CHECK(from_shift_id <> to_shift_id)
);
CREATE TABLE execution.external_obligations (
 tenant_id uuid NOT NULL,id uuid NOT NULL DEFAULT gen_random_uuid(),
 case_id uuid NOT NULL,system_kind text NOT NULL,
 external_record_ref text NOT NULL,obligation_kind text NOT NULL,
 status text NOT NULL DEFAULT 'PENDING'
   CHECK(status IN ('PENDING','SATISFIED','REJECTED','CANCELLED','UNKNOWN')),
 source_version text,observed_at timestamptz,
 PRIMARY KEY(tenant_id,id),
 UNIQUE(tenant_id,case_id,system_kind,external_record_ref),
 FOREIGN KEY(tenant_id,case_id) REFERENCES execution.resolution_cases(tenant_id,id)
);
CREATE TABLE execution.evidence_revisions (
 tenant_id uuid NOT NULL,id uuid NOT NULL DEFAULT gen_random_uuid(),
 case_id uuid NOT NULL,work_item_id uuid,
 revision_of uuid,actor_id uuid NOT NULL,
 evidence_type text NOT NULL,evidence_ref text,
 summary text NOT NULL,recorded_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,case_id) REFERENCES execution.resolution_cases(tenant_id,id),
 FOREIGN KEY(tenant_id,work_item_id) REFERENCES execution.work_items(tenant_id,id),
 FOREIGN KEY(tenant_id,revision_of) REFERENCES execution.evidence_revisions(tenant_id,id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES platform.actors(tenant_id,id)
);
CREATE TABLE execution.case_transitions (
 tenant_id uuid NOT NULL,id uuid NOT NULL DEFAULT gen_random_uuid(),
 case_id uuid NOT NULL,actor_id uuid NOT NULL,
 from_state text NOT NULL,to_state text NOT NULL,
 expected_version integer NOT NULL,
 policy_version text NOT NULL,reason text,
 occurred_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 UNIQUE(tenant_id,case_id,expected_version),
 FOREIGN KEY(tenant_id,case_id) REFERENCES execution.resolution_cases(tenant_id,id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES platform.actors(tenant_id,id)
);
CREATE TRIGGER transition_no_update_delete
 BEFORE UPDATE OR DELETE ON execution.case_transitions FOR EACH ROW
 EXECUTE FUNCTION platform.reject_history_mutation();
CREATE TRIGGER evidence_no_update_delete
 BEFORE UPDATE OR DELETE ON execution.evidence_revisions FOR EACH ROW
 EXECUTE FUNCTION platform.reject_history_mutation();

DO $$
DECLARE name text;
BEGIN
 FOREACH name IN ARRAY ARRAY['source_events','resolution_cases','case_event_links',
 'work_items','shifts','handover_records','external_obligations','evidence_revisions',
 'case_transitions'] LOOP
 EXECUTE format('ALTER TABLE execution.%I ENABLE ROW LEVEL SECURITY',name);
 EXECUTE format('ALTER TABLE execution.%I FORCE ROW LEVEL SECURITY',name);
 EXECUTE format('CREATE POLICY tenant_isolation ON execution.%I USING (tenant_id = platform.current_tenant_id()) WITH CHECK (tenant_id = platform.current_tenant_id())',name);
 END LOOP;
END $$;
-- CONCURRENCY CONTRACT: case transitions and case projection update occur atomically
-- inside the same serialisable/retry-safe transaction with expected_version guard.
-- Independent business record authority and actual role policy enforced in service layer.
