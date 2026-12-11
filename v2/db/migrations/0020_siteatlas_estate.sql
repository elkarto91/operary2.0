CREATE TABLE siteatlas.estate_industries (
    tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    code text NOT NULL,
    name text NOT NULL,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, code)
);

CREATE TABLE siteatlas.estate_organisations (
    tenant_id uuid NOT NULL,
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    industry_id uuid NOT NULL,
    code text NOT NULL,
    name text NOT NULL,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, code),
    FOREIGN KEY (tenant_id, industry_id) REFERENCES siteatlas.estate_industries(tenant_id, id)
);

CREATE TABLE siteatlas.estate_levels (
    tenant_id uuid NOT NULL,
    organisation_id uuid NOT NULL,
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    code text NOT NULL,
    name text NOT NULL,
    PRIMARY KEY (tenant_id, organisation_id, id),
    UNIQUE (tenant_id, organisation_id, code),
    FOREIGN KEY (tenant_id, organisation_id) REFERENCES siteatlas.estate_organisations(tenant_id, id)
);

CREATE TABLE siteatlas.estate_units (
    tenant_id uuid NOT NULL,
    organisation_id uuid NOT NULL,
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    level_id uuid NOT NULL,
    parent_id uuid,
    code text NOT NULL,
    name text NOT NULL,
    PRIMARY KEY (tenant_id, organisation_id, id),
    UNIQUE (tenant_id, organisation_id, code),
    CHECK (id IS DISTINCT FROM parent_id),
    FOREIGN KEY (tenant_id, organisation_id, level_id)
        REFERENCES siteatlas.estate_levels(tenant_id, organisation_id, id),
    FOREIGN KEY (tenant_id, organisation_id, parent_id)
        REFERENCES siteatlas.estate_units(tenant_id, organisation_id, id)
);

CREATE TABLE siteatlas.estate_site_assignments (
    tenant_id uuid NOT NULL,
    site_id uuid NOT NULL,
    organisation_id uuid NOT NULL,
    unit_id uuid,
    PRIMARY KEY (tenant_id, site_id),
    FOREIGN KEY (tenant_id, site_id) REFERENCES platform.sites(tenant_id, id),
    FOREIGN KEY (tenant_id, organisation_id) REFERENCES siteatlas.estate_organisations(tenant_id, id),
    FOREIGN KEY (tenant_id, organisation_id, unit_id)
        REFERENCES siteatlas.estate_units(tenant_id, organisation_id, id)
);
CREATE INDEX estate_assignments_by_organisation
    ON siteatlas.estate_site_assignments(tenant_id, organisation_id, unit_id);

DO $$
DECLARE relation text;
BEGIN
    FOREACH relation IN ARRAY ARRAY['estate_industries', 'estate_organisations',
        'estate_levels', 'estate_units', 'estate_site_assignments']
    LOOP
        EXECUTE format('ALTER TABLE siteatlas.%I ENABLE ROW LEVEL SECURITY', relation);
        EXECUTE format('ALTER TABLE siteatlas.%I FORCE ROW LEVEL SECURITY', relation);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON siteatlas.%I USING (tenant_id = platform.current_tenant_id()) WITH CHECK (tenant_id = platform.current_tenant_id())',
            relation
        );
        EXECUTE format('GRANT SELECT, INSERT ON siteatlas.%I TO operary_app', relation);
    END LOOP;
END $$;

GRANT UPDATE (organisation_id, unit_id) ON siteatlas.estate_site_assignments TO operary_app;
