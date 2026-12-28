-- Versioned tenant-authored taxonomy and proposals. Neither imported reference
-- facts nor these candidates become installed architecture edges by inference.
CREATE TABLE canonical.designer_types (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 kind text NOT NULL CHECK(kind IN ('entity','relationship')),
 code text NOT NULL CHECK(code ~ '^[A-Z][A-Z0-9_]{1,63}$'),
 revision integer NOT NULL CHECK(revision >= 1),
 label text NOT NULL CHECK(length(btrim(label)) BETWEEN 1 AND 160),
 description text NOT NULL DEFAULT '' CHECK(length(description)<=1000),
 base_entity_type text,
 from_entity_type text,
 to_entity_type text,
 property_schema jsonb NOT NULL DEFAULT '[]' CHECK(jsonb_typeof(property_schema)='array'),
 created_by uuid NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,kind,code,revision),
 FOREIGN KEY(tenant_id,created_by) REFERENCES platform.actors(tenant_id,id),
 CHECK ((kind='entity' AND base_entity_type IS NOT NULL AND from_entity_type IS NULL AND to_entity_type IS NULL)
     OR (kind='relationship' AND base_entity_type IS NULL AND from_entity_type IS NOT NULL AND to_entity_type IS NOT NULL)),
 CHECK(base_entity_type IN ('site','industry','organisation','level','unit','area','equipment','product','deployment','case','event','architecture_node')),
 CHECK(from_entity_type IN ('site','industry','organisation','level','unit','area','equipment','product','deployment','case','event','architecture_node','any')),
 CHECK(to_entity_type IN ('site','industry','organisation','level','unit','area','equipment','product','deployment','case','event','architecture_node','any'))
);
-- Property schemas are deliberately small: named text, boolean or numeric values.
CREATE FUNCTION canonical.validate_designer_type() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,canonical AS $$
DECLARE p jsonb; keys text[]:=ARRAY[]::text[];
BEGIN
 IF jsonb_array_length(NEW.property_schema)>24 THEN RAISE EXCEPTION 'property schema too large' USING ERRCODE='23514'; END IF;
 FOR p IN SELECT value FROM jsonb_array_elements(NEW.property_schema) LOOP
  IF jsonb_typeof(p)<>'object' OR jsonb_typeof(p->'key') IS DISTINCT FROM 'string'
     OR (p->>'key') !~ '^[a-z][a-z0-9_]{0,47}$' OR (p->>'key')=ANY(keys)
     OR jsonb_typeof(p->'label') IS DISTINCT FROM 'string'
     OR length(btrim(p->>'label')) NOT BETWEEN 1 AND 100
     OR jsonb_typeof(p->'kind') IS DISTINCT FROM 'string'
     OR (p->>'kind') NOT IN ('text','number','boolean')
     OR jsonb_typeof(p->'required') IS DISTINCT FROM 'boolean'
     OR p - ARRAY['key','label','kind','required'] <> '{}'::jsonb
  THEN RAISE EXCEPTION 'invalid property definition' USING ERRCODE='23514'; END IF;
  keys:=array_append(keys,p->>'key');
 END LOOP;
 RETURN NEW;
END $$;
CREATE TRIGGER validate_type BEFORE INSERT ON canonical.designer_types
 FOR EACH ROW EXECUTE FUNCTION canonical.validate_designer_type();

CREATE FUNCTION canonical.designer_properties_valid(schema_value jsonb, supplied jsonb) RETURNS boolean
LANGUAGE plpgsql IMMUTABLE SET search_path=pg_catalog AS $$
DECLARE p jsonb; k text; v jsonb; expected text;
BEGIN
 IF jsonb_typeof(supplied) IS DISTINCT FROM 'object' OR octet_length(supplied::text)>12000 THEN RETURN false; END IF;
 FOR k,v IN SELECT key,value FROM jsonb_each(supplied) LOOP
  SELECT x.value->>'kind' INTO expected FROM jsonb_array_elements(schema_value) x WHERE x.value->>'key'=k;
  IF expected IS NULL OR jsonb_typeof(v) IS DISTINCT FROM (CASE expected WHEN 'text' THEN 'string' ELSE expected END)
     OR (expected='text' AND (length(v #>> '{}')>1000 OR length(btrim(v #>> '{}'))=0))
  THEN RETURN false; END IF;
 END LOOP;
 FOR p IN SELECT value FROM jsonb_array_elements(schema_value) LOOP
  IF (p->>'required')::boolean AND NOT supplied ? (p->>'key') THEN RETURN false; END IF;
 END LOOP;
 RETURN true;
END $$;

CREATE TABLE canonical.relationship_candidates (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 type_kind text NOT NULL DEFAULT 'relationship' CHECK(type_kind='relationship'),
 type_code text NOT NULL,
 type_revision integer NOT NULL,
 from_key text NOT NULL CHECK(length(from_key) BETWEEN 1 AND 512),
 to_key text NOT NULL CHECK(length(to_key) BETWEEN 1 AND 512),
 -- Snapshot captured from live canonical registry, not from caller.
 from_label text NOT NULL DEFAULT '',
 to_label text NOT NULL DEFAULT '',
 direction text NOT NULL CHECK(direction IN ('directed','bidirectional')),
 design_state text NOT NULL CHECK(design_state IN ('as_is_claim','target','transition')),
 status text NOT NULL DEFAULT 'candidate' CHECK(status='candidate'),
 evidence_state text NOT NULL DEFAULT 'unverified' CHECK(evidence_state='unverified'),
 purpose text NOT NULL CHECK(length(btrim(purpose)) BETWEEN 1 AND 500),
 protocol text NOT NULL DEFAULT '' CHECK(length(protocol)<=160),
 payload text NOT NULL DEFAULT '' CHECK(length(payload)<=1000),
 frequency text NOT NULL DEFAULT '' CHECK(length(frequency)<=200),
 security_boundary text NOT NULL DEFAULT '' CHECK(length(security_boundary)<=500),
 owner_ref text NOT NULL DEFAULT '' CHECK(length(owner_ref)<=200),
 evidence_ref text NOT NULL DEFAULT '' CHECK(length(evidence_ref)<=500),
 valid_from timestamptz, valid_until timestamptz,
 properties jsonb NOT NULL DEFAULT '{}' CHECK(jsonb_typeof(properties)='object'),
 created_by uuid NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,type_kind,type_code,type_revision) REFERENCES canonical.designer_types(tenant_id,kind,code,revision),
 FOREIGN KEY(tenant_id,created_by) REFERENCES platform.actors(tenant_id,id),
 CHECK(from_key<>to_key),
 CHECK(valid_until IS NULL OR valid_from IS NULL OR valid_until>valid_from)
);
CREATE INDEX relationship_candidate_from ON canonical.relationship_candidates(tenant_id,from_key);
CREATE INDEX relationship_candidate_to ON canonical.relationship_candidates(tenant_id,to_key);
CREATE TABLE canonical.entity_classification_candidates (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 type_kind text NOT NULL DEFAULT 'entity' CHECK(type_kind='entity'),
 type_code text NOT NULL,
 type_revision integer NOT NULL,
 entity_key text NOT NULL CHECK(length(entity_key) BETWEEN 1 AND 512),
 entity_label text NOT NULL DEFAULT '',
 status text NOT NULL DEFAULT 'candidate' CHECK(status='candidate'),
 evidence_state text NOT NULL DEFAULT 'unverified' CHECK(evidence_state='unverified'),
 evidence_ref text NOT NULL DEFAULT '' CHECK(length(evidence_ref)<=500),
 properties jsonb NOT NULL DEFAULT '{}' CHECK(jsonb_typeof(properties)='object'),
 created_by uuid NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,type_kind,type_code,type_revision) REFERENCES canonical.designer_types(tenant_id,kind,code,revision),
 FOREIGN KEY(tenant_id,created_by) REFERENCES platform.actors(tenant_id,id)
);
CREATE INDEX entity_classification_candidate_key ON canonical.entity_classification_candidates(tenant_id,entity_key);

-- A canonical entity is a UNION view, not an FK target. Check existence and kind
-- against live tenant-scoped canonical keys at the write boundary. Existing
-- candidate history is retained if an endpoint later disappears.
CREATE FUNCTION canonical.validate_relationship_candidate() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,canonical AS $$
DECLARE definition canonical.designer_types%ROWTYPE; from_kind text; to_kind text;
BEGIN
 SELECT * INTO STRICT definition FROM canonical.designer_types
 WHERE tenant_id=NEW.tenant_id AND kind='relationship' AND code=NEW.type_code AND revision=NEW.type_revision;
 SELECT entity_type,label INTO from_kind,NEW.from_label FROM canonical.entities WHERE tenant_id=NEW.tenant_id AND entity_key=NEW.from_key;
 SELECT entity_type,label INTO to_kind,NEW.to_label FROM canonical.entities WHERE tenant_id=NEW.tenant_id AND entity_key=NEW.to_key;
 IF from_kind IS NULL OR to_kind IS NULL THEN RAISE EXCEPTION 'canonical endpoint missing' USING ERRCODE='23503'; END IF;
 IF (definition.from_entity_type<>'any' AND definition.from_entity_type<>from_kind)
   OR (definition.to_entity_type<>'any' AND definition.to_entity_type<>to_kind)
   OR NOT canonical.designer_properties_valid(definition.property_schema,NEW.properties)
 THEN RAISE EXCEPTION 'candidate does not satisfy type definition' USING ERRCODE='23514'; END IF;
 RETURN NEW;
EXCEPTION WHEN no_data_found THEN RAISE EXCEPTION 'candidate type revision missing' USING ERRCODE='23503';
END $$;
CREATE TRIGGER validate_candidate BEFORE INSERT ON canonical.relationship_candidates
 FOR EACH ROW EXECUTE FUNCTION canonical.validate_relationship_candidate();

CREATE FUNCTION canonical.validate_entity_classification_candidate() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,canonical AS $$
DECLARE definition canonical.designer_types%ROWTYPE; base_kind text;
BEGIN
 SELECT * INTO STRICT definition FROM canonical.designer_types
 WHERE tenant_id=NEW.tenant_id AND kind='entity' AND code=NEW.type_code AND revision=NEW.type_revision;
 SELECT entity_type,label INTO base_kind,NEW.entity_label FROM canonical.entities WHERE tenant_id=NEW.tenant_id AND entity_key=NEW.entity_key;
 IF base_kind IS NULL THEN RAISE EXCEPTION 'canonical entity missing' USING ERRCODE='23503'; END IF;
 IF definition.base_entity_type<>base_kind OR NOT canonical.designer_properties_valid(definition.property_schema,NEW.properties)
 THEN RAISE EXCEPTION 'candidate does not satisfy entity type definition' USING ERRCODE='23514'; END IF;
 RETURN NEW;
EXCEPTION WHEN no_data_found THEN RAISE EXCEPTION 'candidate type revision missing' USING ERRCODE='23503';
END $$;
CREATE TRIGGER validate_classification BEFORE INSERT ON canonical.entity_classification_candidates
 FOR EACH ROW EXECUTE FUNCTION canonical.validate_entity_classification_candidate();

DO $$ DECLARE t text; BEGIN
 FOREACH t IN ARRAY ARRAY['designer_types','relationship_candidates','entity_classification_candidates'] LOOP
  EXECUTE format('ALTER TABLE canonical.%I ENABLE ROW LEVEL SECURITY',t);
  EXECUTE format('ALTER TABLE canonical.%I FORCE ROW LEVEL SECURITY',t);
  EXECUTE format('CREATE POLICY tenant_isolation ON canonical.%I USING (tenant_id=platform.current_tenant_id()) WITH CHECK (tenant_id=platform.current_tenant_id())',t);
  EXECUTE format('CREATE TRIGGER immutable_history BEFORE UPDATE OR DELETE ON canonical.%I FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation()',t);
 END LOOP;
END $$;
GRANT SELECT,INSERT ON canonical.designer_types,canonical.relationship_candidates,canonical.entity_classification_candidates TO operary_app;
