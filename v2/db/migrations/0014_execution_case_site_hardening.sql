-- 0014: Harden Phase 14 event/case site attribution for existing rows.
-- Reject any pre-existing case/event association spanning sites before backfill.
DO $$
BEGIN
 IF EXISTS(
   SELECT 1 FROM execution.case_event_links l
   JOIN execution.resolution_cases c ON c.tenant_id=l.tenant_id AND c.id=l.case_id
   JOIN execution.source_events e ON e.tenant_id=l.tenant_id AND e.id=l.event_id
   WHERE c.site_id<>e.site_id
 ) THEN
  RAISE EXCEPTION 'Refusing migration: cross-site case-event links require adjudication';
 END IF;
END $$;
UPDATE execution.case_event_links l
 SET site_id=c.site_id
 FROM execution.resolution_cases c
 WHERE c.tenant_id=l.tenant_id AND c.id=l.case_id AND l.site_id IS NULL;
ALTER TABLE execution.case_event_links ALTER COLUMN site_id SET NOT NULL;
-- Source-event identity is external and immutable once accepted for synthetic POC.
CREATE TRIGGER execution_source_event_append_only
 BEFORE UPDATE OR DELETE ON execution.source_events FOR EACH ROW
 EXECUTE FUNCTION platform.reject_history_mutation();
