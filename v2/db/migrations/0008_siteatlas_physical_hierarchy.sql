-- 0008 SiteAtlas physical hierarchy and deployment provenance.
-- Physical site contains areas; an area contains equipment; deployments may be
-- associated with one area and one equipment instance. Industry-neutral schema.
-- Migration must run with the schema owner role and be regression tested.
ALTER TABLE siteatlas.areas
  ADD CONSTRAINT areas_tenant_id_site_id_unique UNIQUE (tenant_id,id,site_id);
ALTER TABLE siteatlas.areas
  ADD CONSTRAINT areas_parent_same_site
  FOREIGN KEY (tenant_id,parent_id,site_id)
  REFERENCES siteatlas.areas(tenant_id,id,site_id);

CREATE TABLE siteatlas.equipment (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid NOT NULL,
 area_id uuid NOT NULL,
 equipment_code text NOT NULL,
 display_name text NOT NULL,
 equipment_kind text NOT NULL,
 evidence_state text NOT NULL DEFAULT 'candidate'
  CHECK(evidence_state IN ('synthetic','candidate','unverified','verified','conflicted')),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 UNIQUE(tenant_id,site_id,equipment_code),
 UNIQUE(tenant_id,id,site_id),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,area_id,site_id) REFERENCES siteatlas.areas(tenant_id,id,site_id)
);
ALTER TABLE siteatlas.equipment ENABLE ROW LEVEL SECURITY;
ALTER TABLE siteatlas.equipment FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON siteatlas.equipment
 USING(tenant_id=platform.current_tenant_id())
 WITH CHECK(tenant_id=platform.current_tenant_id());

ALTER TABLE siteatlas.deployments
 ADD COLUMN area_id uuid,
 ADD COLUMN equipment_id uuid;
ALTER TABLE siteatlas.deployments
 ADD CONSTRAINT deployments_area_same_site
 FOREIGN KEY(tenant_id,area_id,site_id)
 REFERENCES siteatlas.areas(tenant_id,id,site_id);
ALTER TABLE siteatlas.deployments
 ADD CONSTRAINT deployments_equipment_same_site
 FOREIGN KEY(tenant_id,equipment_id,site_id)
 REFERENCES siteatlas.equipment(tenant_id,id,site_id);

CREATE INDEX equipment_site_area_idx ON siteatlas.equipment(tenant_id,site_id,area_id);
CREATE INDEX deployments_site_area_idx ON siteatlas.deployments(tenant_id,site_id,area_id);

-- Keep surface bounded to the first synthetic POC vertical slice.
GRANT SELECT,INSERT ON siteatlas.areas,siteatlas.equipment TO operary_app;
GRANT INSERT ON siteatlas.technology_products,siteatlas.deployments TO operary_app;
-- No UPDATE/DELETE privilege here: future corrections must be versioned with evidence.
