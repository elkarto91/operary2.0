-- Additive indexes supporting bounded site graph keyset pages and focused traversal.
-- Existing legacy IDs, relationship assertions and access policies are unchanged.
CREATE INDEX atlas_graph_nodes_page_idx ON siteatlas.architecture_nodes(tenant_id,site_id,id);
CREATE INDEX atlas_graph_edges_page_idx ON siteatlas.architecture_edges(tenant_id,site_id,id);
CREATE INDEX atlas_graph_edges_from_page_idx ON siteatlas.architecture_edges(tenant_id,site_id,from_node_id,id);
CREATE INDEX atlas_graph_edges_to_page_idx ON siteatlas.architecture_edges(tenant_id,site_id,to_node_id,id);
