-- 0002: SiteAtlas domain, industry-agnostic model with FMCG as data configuration.
-- NOT production validated. Enforce app database role not owning tables or BYPASSRLS.
CREATE TABLE siteatlas.industry_templates (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 code text NOT NULL,
 name text NOT NULL,
 version integer NOT NULL CHECK(version > 0),
 status text NOT NULL DEFAULT 'draft' CHECK(status IN ('draft','published','retired')),
 PRIMARY KEY(tenant_id,id), UNIQUE(tenant_id,code,version)
);
CREATE TABLE siteatlas.site_types (
 tenant_id uuid NOT NULL, id uuid NOT NULL DEFAULT gen_random_uuid(),
 template_id uuid NOT NULL, code text NOT NULL, name text NOT NULL,
 PRIMARY KEY(tenant_id,id), UNIQUE(tenant_id,template_id,code),
 FOREIGN KEY(tenant_id,template_id) REFERENCES siteatlas.industry_templates(tenant_id,id)
);
CREATE TABLE siteatlas.site_type_versions (
 tenant_id uuid NOT NULL, id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_type_id uuid NOT NULL, version integer NOT NULL CHECK(version > 0),
 status text NOT NULL DEFAULT 'draft' CHECK(status IN ('draft','published','retired')),
 expected_areas jsonb NOT NULL DEFAULT '[]'::jsonb CHECK(jsonb_typeof(expected_areas)='array'),
 expected_technologies jsonb NOT NULL DEFAULT '[]'::jsonb CHECK(jsonb_typeof(expected_technologies)='array'),
 published_by uuid, published_at timestamptz,
 PRIMARY KEY(tenant_id,id), UNIQUE(tenant_id,site_type_id,version),
 FOREIGN KEY(tenant_id,site_type_id) REFERENCES siteatlas.site_types(tenant_id,id),
 FOREIGN KEY(tenant_id,published_by) REFERENCES platform.actors(tenant_id,id),
 CHECK(status <> 'published' OR (published_by IS NOT NULL AND published_at IS NOT NULL))
);
CREATE TABLE siteatlas.capabilities (
 tenant_id uuid NOT NULL, id uuid NOT NULL DEFAULT gen_random_uuid(),
 template_id uuid NOT NULL, code text NOT NULL, name text NOT NULL,
 PRIMARY KEY(tenant_id,id), UNIQUE(tenant_id,template_id,code),
 FOREIGN KEY(tenant_id,template_id) REFERENCES siteatlas.industry_templates(tenant_id,id)
);
CREATE TABLE siteatlas.site_profiles (
 tenant_id uuid NOT NULL, site_id uuid NOT NULL,
 primary_type_version_id uuid,
 PRIMARY KEY(tenant_id,site_id),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,primary_type_version_id) REFERENCES siteatlas.site_type_versions(tenant_id,id)
);
CREATE TABLE siteatlas.site_capabilities (
 tenant_id uuid NOT NULL,site_id uuid NOT NULL,capability_id uuid NOT NULL,
 verification text NOT NULL DEFAULT 'candidate'
    CHECK(verification IN ('candidate','verified','rejected','historical')),
 PRIMARY KEY(tenant_id,site_id,capability_id),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,capability_id) REFERENCES siteatlas.capabilities(tenant_id,id)
);
CREATE TABLE siteatlas.areas (
 tenant_id uuid NOT NULL,id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid NOT NULL,parent_id uuid,code text NOT NULL,name text NOT NULL,
 area_kind text NOT NULL,
 PRIMARY KEY(tenant_id,id), UNIQUE(tenant_id,site_id,code),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,parent_id) REFERENCES siteatlas.areas(tenant_id,id)
);
CREATE TABLE siteatlas.technology_products (
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 vendor text NOT NULL, family text NOT NULL, model text NOT NULL, category text NOT NULL,
 PRIMARY KEY(tenant_id,id), UNIQUE(tenant_id,vendor,family,model)
);
CREATE TABLE siteatlas.deployments (
 tenant_id uuid NOT NULL, id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid NOT NULL, product_id uuid NOT NULL,
 instance_code text NOT NULL, version text,
 lifecycle text NOT NULL DEFAULT 'unknown' CHECK(lifecycle IN
 ('unknown','current','transition','target','retired','reference')),
 assertion_status text NOT NULL DEFAULT 'synthetic' CHECK(assertion_status IN
 ('synthetic','candidate','unverified','verified','conflicted')),
 PRIMARY KEY(tenant_id,id), UNIQUE(tenant_id,site_id,instance_code),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,product_id) REFERENCES siteatlas.technology_products(tenant_id,id)
);
CREATE TABLE siteatlas.architecture_nodes (
 tenant_id uuid NOT NULL, id uuid NOT NULL DEFAULT gen_random_uuid(),
 site_id uuid, deployment_id uuid, kind text NOT NULL, display_name text NOT NULL,
 state text NOT NULL DEFAULT 'current' CHECK(state IN
 ('current','transition','target','reference','historical')),
 classification jsonb NOT NULL DEFAULT '{}'::jsonb,
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 FOREIGN KEY(tenant_id,deployment_id) REFERENCES siteatlas.deployments(tenant_id,id)
);
CREATE TABLE siteatlas.architecture_edges (
 tenant_id uuid NOT NULL,id uuid NOT NULL DEFAULT gen_random_uuid(),
 from_node_id uuid NOT NULL,to_node_id uuid NOT NULL,
 relation_type text NOT NULL,
 state text NOT NULL DEFAULT 'current' CHECK(state IN
 ('current','transition','target','reference','historical')),
 assertion_status text NOT NULL DEFAULT 'candidate' CHECK(assertion_status IN
 ('synthetic','candidate','unverified','verified','conflicted')),
 valid_from timestamptz,valid_until timestamptz,
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,from_node_id) REFERENCES siteatlas.architecture_nodes(tenant_id,id),
 FOREIGN KEY(tenant_id,to_node_id) REFERENCES siteatlas.architecture_nodes(tenant_id,id),
 CHECK(from_node_id <> to_node_id),
 CHECK(valid_until IS NULL OR valid_from IS NULL OR valid_until > valid_from)
);
CREATE INDEX idx_siteatlas_edges_from ON siteatlas.architecture_edges(tenant_id,state,from_node_id);
CREATE INDEX idx_siteatlas_edges_to ON siteatlas.architecture_edges(tenant_id,state,to_node_id);
CREATE TABLE siteatlas.integration_interfaces (
 tenant_id uuid NOT NULL,id uuid NOT NULL DEFAULT gen_random_uuid(),
 source_node_id uuid NOT NULL,target_node_id uuid NOT NULL,
 purpose text NOT NULL,contract_version text,
 status text NOT NULL DEFAULT 'candidate' CHECK(status IN
 ('candidate','current','transition','target','retired','unknown')),
 migration_action text CHECK(migration_action IN ('retain','modify','replace','retire','unknown')),
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,source_node_id) REFERENCES siteatlas.architecture_nodes(tenant_id,id),
 FOREIGN KEY(tenant_id,target_node_id) REFERENCES siteatlas.architecture_nodes(tenant_id,id)
);
CREATE TABLE siteatlas.source_assertions (
 tenant_id uuid NOT NULL,id uuid NOT NULL DEFAULT gen_random_uuid(),
 node_id uuid NOT NULL,field_name text NOT NULL,asserted_value jsonb NOT NULL,
 source_kind text NOT NULL,source_reference text NOT NULL,
 confidence text NOT NULL CHECK(confidence IN ('high','medium','low','unknown')),
 verification text NOT NULL DEFAULT 'candidate' CHECK(verification IN
 ('candidate','accepted','rejected','conflicted','superseded')),
 source_recorded_at timestamptz,ingested_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,node_id) REFERENCES siteatlas.architecture_nodes(tenant_id,id)
);
CREATE INDEX idx_siteatlas_assertions_node ON siteatlas.source_assertions(tenant_id,node_id,field_name);
DO $$
DECLARE name text;
BEGIN
 FOREACH name IN ARRAY ARRAY['industry_templates','site_types','site_type_versions',
 'capabilities','site_profiles','site_capabilities','areas','technology_products',
 'deployments','architecture_nodes','architecture_edges','integration_interfaces',
 'source_assertions'] LOOP
 EXECUTE format('ALTER TABLE siteatlas.%I ENABLE ROW LEVEL SECURITY',name);
 EXECUTE format('ALTER TABLE siteatlas.%I FORCE ROW LEVEL SECURITY',name);
 EXECUTE format('CREATE POLICY tenant_isolation ON siteatlas.%I USING (tenant_id = platform.current_tenant_id()) WITH CHECK (tenant_id = platform.current_tenant_id())',name);
 END LOOP;
END $$;
-- Add app role grants in dedicated deployment role provisioning. Deny direct cross-module
-- table access to other product services. Check RLS and ownership before any production pilot.
