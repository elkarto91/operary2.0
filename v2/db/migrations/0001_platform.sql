-- Operary 2.0 migration 0001: foundation.
-- PostgreSQL 16+ proposed; apply with a migration runner in a controlled transaction.
-- SECURITY: app role must not own these tables, be superuser, or have BYPASSRLS.
CREATE SCHEMA IF NOT EXISTS platform;
CREATE SCHEMA IF NOT EXISTS siteatlas;
CREATE SCHEMA IF NOT EXISTS execution;

CREATE OR REPLACE FUNCTION platform.current_tenant_id() RETURNS uuid
LANGUAGE sql STABLE AS $$
  SELECT NULLIF(current_setting('app.tenant_id', true), '')::uuid
$$;
COMMENT ON FUNCTION platform.current_tenant_id() IS
  'Only trustworthy after verified identity sets app.tenant_id transaction-locally; never accept a caller-supplied tenant header.';

CREATE TABLE platform.tenants (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  slug text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9][a-z0-9-]{1,62}$'),
  name text NOT NULL CHECK (length(btrim(name)) > 0),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended','retired')),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE platform.actors (
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  issuer text NOT NULL,
  external_subject text NOT NULL,
  display_name text NOT NULL,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','disabled')),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,id),
  UNIQUE (tenant_id,issuer,external_subject)
);

CREATE TABLE platform.sites (
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  site_code text NOT NULL,
  display_name text NOT NULL,
  country_code char(2),
  lifecycle text NOT NULL DEFAULT 'candidate'
    CHECK (lifecycle IN ('candidate','active','transition','retired','unknown')),
  classification text NOT NULL DEFAULT 'synthetic'
    CHECK (classification IN ('synthetic','verified','unverified','historical')),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,id),
  UNIQUE (tenant_id,site_code)
);

CREATE TABLE platform.memberships (
  tenant_id uuid NOT NULL,
  actor_id uuid NOT NULL,
  role_code text NOT NULL
    CHECK (role_code IN ('tenant_admin','site_admin','architect','ot_security',
                        'operator','supervisor','maintenance','quality','auditor','integrator')),
  site_id uuid,
  granted_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id,actor_id,role_code),
  FOREIGN KEY (tenant_id,actor_id) REFERENCES platform.actors(tenant_id,id),
  FOREIGN KEY (tenant_id,site_id) REFERENCES platform.sites(tenant_id,id)
);
-- Scope future roles via a separate site-grants relation, not via arbitrary role strings.
CREATE TABLE platform.site_grants (
  tenant_id uuid NOT NULL,
  actor_id uuid NOT NULL,
  site_id uuid NOT NULL,
  role_code text NOT NULL,
  PRIMARY KEY (tenant_id,actor_id,site_id,role_code),
  FOREIGN KEY (tenant_id,actor_id) REFERENCES platform.actors(tenant_id,id),
  FOREIGN KEY (tenant_id,site_id) REFERENCES platform.sites(tenant_id,id)
);

CREATE TABLE platform.audit_events (
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  actor_id uuid,
  event_type text NOT NULL,
  entity_kind text NOT NULL,
  entity_id uuid NOT NULL,
  occurred_at timestamptz NOT NULL DEFAULT now(),
  request_id text,
  source_reference text,
  before_state jsonb,
  after_state jsonb,
  details jsonb NOT NULL DEFAULT '{}'::jsonb,
  PRIMARY KEY (tenant_id,id),
  FOREIGN KEY (tenant_id,actor_id) REFERENCES platform.actors(tenant_id,id)
);
CREATE INDEX idx_audit_entity ON platform.audit_events
  (tenant_id,entity_kind,entity_id,occurred_at);

CREATE TABLE platform.inbox_messages (
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  source_key text NOT NULL,
  external_event_id text NOT NULL,
  payload jsonb NOT NULL,
  received_at timestamptz NOT NULL DEFAULT now(),
  processed_at timestamptz,
  outcome text NOT NULL DEFAULT 'received'
    CHECK (outcome IN ('received','processed','rejected','retry')),
  PRIMARY KEY (tenant_id,id),
  UNIQUE (tenant_id,source_key,external_event_id)
);
CREATE INDEX idx_inbox_pending ON platform.inbox_messages
  (tenant_id,received_at) WHERE processed_at IS NULL;

CREATE TABLE platform.outbox_messages (
  tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
  id uuid NOT NULL DEFAULT gen_random_uuid(),
  message_type text NOT NULL,
  aggregate_kind text NOT NULL,
  aggregate_id uuid NOT NULL,
  payload jsonb NOT NULL,
  idempotency_key text NOT NULL,
  status text NOT NULL DEFAULT 'pending'
    CHECK (status IN ('pending','leased','delivered','dead')),
  attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  available_at timestamptz NOT NULL DEFAULT now(),
  lease_until timestamptz,
  last_error text,
  created_at timestamptz NOT NULL DEFAULT now(),
  delivered_at timestamptz,
  PRIMARY KEY (tenant_id,id),
  UNIQUE (tenant_id,idempotency_key)
);
CREATE INDEX idx_outbox_ready ON platform.outbox_messages
 (available_at) WHERE status IN ('pending','leased');

-- Deny silent mutation of append-only business history even if a buggy service attempts it.
CREATE OR REPLACE FUNCTION platform.reject_history_mutation() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'append-only history table: %', TG_TABLE_NAME;
END;
$$;
CREATE TRIGGER audit_no_update_delete BEFORE UPDATE OR DELETE ON platform.audit_events
  FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation();

-- RLS enforced for every application table; policies fail closed when tenant context is absent.
ALTER TABLE platform.tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE platform.tenants FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_self ON platform.tenants USING (id = platform.current_tenant_id())
  WITH CHECK (id = platform.current_tenant_id());
DO $$
DECLARE tbl text;
BEGIN
  FOREACH tbl IN ARRAY ARRAY['actors','sites','memberships','site_grants',
                              'audit_events','inbox_messages','outbox_messages']
  LOOP
    EXECUTE format('ALTER TABLE platform.%I ENABLE ROW LEVEL SECURITY',tbl);
    EXECUTE format('ALTER TABLE platform.%I FORCE ROW LEVEL SECURITY',tbl);
    EXECUTE format('CREATE POLICY tenant_isolation ON platform.%I USING (tenant_id = platform.current_tenant_id()) WITH CHECK (tenant_id = platform.current_tenant_id())',tbl);
  END LOOP;
END $$;

-- APP CONTRACT: BEGIN; SELECT set_config('app.tenant_id', $verified_tenant, true);
-- ... business statements ...; COMMIT.
-- Migration owner and runtime role must be distinct. Test RLS with ordinary runtime role.
