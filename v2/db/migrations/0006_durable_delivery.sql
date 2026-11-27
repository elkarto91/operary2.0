-- PR-04: leased, fenced inbox/outbox delivery; do not alter earlier applied migrations.
ALTER TABLE platform.outbox_messages
  ADD COLUMN lease_token uuid,
  ADD COLUMN leased_by text,
  ADD COLUMN last_attempt_at timestamptz,
  ADD COLUMN dead_at timestamptz;
ALTER TABLE platform.outbox_messages ADD CONSTRAINT outbox_lease_consistent CHECK (
  (status = 'leased' AND lease_token IS NOT NULL AND leased_by IS NOT NULL AND lease_until IS NOT NULL)
  OR
  (status <> 'leased' AND lease_token IS NULL AND leased_by IS NULL AND lease_until IS NULL)
);
CREATE INDEX idx_outbox_recoverable ON platform.outbox_messages
  (available_at, lease_until, created_at) WHERE status IN ('pending','leased');
CREATE TABLE platform.delivery_attempts (
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  outbox_message_id uuid NOT NULL,
  lease_token uuid NOT NULL,
  attempt_number integer NOT NULL CHECK (attempt_number > 0),
  outcome text NOT NULL CHECK (outcome IN ('delivered','retry','dead')),
  error_code text,
  occurred_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,id),
  UNIQUE (tenant_id,outbox_message_id,attempt_number),
  FOREIGN KEY (tenant_id,outbox_message_id) REFERENCES platform.outbox_messages(tenant_id,id)
);
CREATE TRIGGER delivery_attempt_no_update_delete
  BEFORE UPDATE OR DELETE ON platform.delivery_attempts
  FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation();
ALTER TABLE platform.delivery_attempts ENABLE ROW LEVEL SECURITY;
ALTER TABLE platform.delivery_attempts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON platform.delivery_attempts
 USING (tenant_id = platform.current_tenant_id())
 WITH CHECK (tenant_id = platform.current_tenant_id());

-- NOLOGIN worker role, granted only to a separately provisioned dedicated worker login.
-- Worker can set tenant context by trusted dispatch, NOT from an end-user request/header.
DO $$
BEGIN
 IF NOT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='operary_worker') THEN
  CREATE ROLE operary_worker NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
 END IF;
END $$;
GRANT USAGE ON SCHEMA platform TO operary_worker;
GRANT SELECT ON platform.tenants TO operary_worker;
GRANT SELECT,INSERT,UPDATE ON platform.inbox_messages,platform.outbox_messages TO operary_worker;
GRANT SELECT,INSERT ON platform.delivery_attempts TO operary_worker;
-- No actor, site, audit or business domain write grants. Promotion of inbox events
-- to domain aggregates belongs in a separate reviewed domain transaction contract.
