-- 0009: SiteAtlas typed relationships, site-bound endpoints and provenance.
-- Use one site-scoped node per physical equipment or deployment record.
ALTER TABLE siteatlas.architecture_nodes
 ADD COLUMN entity_kind text,
 ADD COLUMN equipment_id uuid,
 ADD CONSTRAINT node_equipment_fk FOREIGN KEY (tenant_id,equipment_id,site_id)
 REFERENCES siteatlas.equipment(tenant_id,id,site_id),
 ADD CONSTRAINT node_deployment_fk FOREIGN KEY (tenant_id,deployment_id)
 REFERENCES siteatlas.deployments(tenant_id,id),
 ADD CONSTRAINT node_entity_kind_ck CHECK(entity_kind IS NULL OR entity_kind IN ('equipment','deployment','service'));
CREATE UNIQUE INDEX atlas_one_equipment_node ON siteatlas.architecture_nodes(tenant_id,equipment_id,state) WHERE equipment_id IS NOT NULL;
CREATE UNIQUE INDEX atlas_one_deployment_node ON siteatlas.architecture_nodes(tenant_id,deployment_id,state) WHERE deployment_id IS NOT NULL;
ALTER TABLE siteatlas.architecture_nodes ADD CONSTRAINT atlas_nodes_site_unique UNIQUE(tenant_id,id,site_id);
ALTER TABLE siteatlas.architecture_edges ADD COLUMN site_id uuid,
 ADD COLUMN evidence_ref text,
 ADD COLUMN confidence text NOT NULL DEFAULT 'unknown'
   CHECK(confidence IN ('high','medium','low','unknown')),
 ADD COLUMN created_by uuid,
 ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
 ADD CONSTRAINT atlas_edge_site_fk FOREIGN KEY(tenant_id,site_id) REFERENCES platform.sites(tenant_id,id),
 ADD CONSTRAINT atlas_edge_source_same_site FOREIGN KEY(tenant_id,from_node_id,site_id)
 REFERENCES siteatlas.architecture_nodes(tenant_id,id,site_id),
 ADD CONSTRAINT atlas_edge_target_same_site FOREIGN KEY(tenant_id,to_node_id,site_id)
 REFERENCES siteatlas.architecture_nodes(tenant_id,id,site_id),
 ADD CONSTRAINT atlas_edge_creator FOREIGN KEY(tenant_id,created_by) REFERENCES platform.actors(tenant_id,id),
 ADD CONSTRAINT atlas_edge_relation_ck CHECK(relation_type IN
 ('DEPENDS_ON','CONNECTS_TO','HOSTS','SENDS_DATA_TO','SUPPORTS_OPERATION','LOCATED_AT'));
-- Old schemas had optional site_id on nodes; new API only creates explicitly site scoped nodes.
CREATE INDEX atlas_edge_site_idx ON siteatlas.architecture_edges(tenant_id,site_id,state);
GRANT SELECT,INSERT ON siteatlas.architecture_nodes,siteatlas.architecture_edges TO operary_app;
