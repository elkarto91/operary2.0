-- Additive canonical read model v1. No data copies, no legacy write-path changes.
-- SECURITY INVOKER preserves underlying RLS and runtime privileges (PostgreSQL 15+).
CREATE SCHEMA canonical;
GRANT USAGE ON SCHEMA canonical TO operary_app;
CREATE VIEW canonical.entities WITH (security_invoker=true) AS
SELECT tenant_id, 'site:'||(id)::text AS entity_key, 'site'::text AS entity_type, display_name AS label, (id)::uuid AS site_id, (lifecycle)::text AS lifecycle, (classification)::text AS evidence_state, jsonb_build_object('code',site_code,'country_code',country_code) AS attributes FROM platform.sites
UNION ALL
SELECT tenant_id, 'industry:'||(id)::text AS entity_key, 'industry'::text AS entity_type, name AS label, (NULL)::uuid AS site_id, (NULL)::text AS lifecycle, (NULL)::text AS evidence_state, jsonb_build_object('code',code) AS attributes FROM siteatlas.estate_industries
UNION ALL
SELECT tenant_id, 'organisation:'||(id)::text AS entity_key, 'organisation'::text AS entity_type, name AS label, (NULL)::uuid AS site_id, (NULL)::text AS lifecycle, (NULL)::text AS evidence_state, jsonb_build_object('code',code) AS attributes FROM siteatlas.estate_organisations
UNION ALL
SELECT tenant_id, 'level:'||(organisation_id::text||':'||id)::text AS entity_key, 'level'::text AS entity_type, name AS label, (NULL)::uuid AS site_id, (NULL)::text AS lifecycle, (NULL)::text AS evidence_state, jsonb_build_object('code',code) AS attributes FROM siteatlas.estate_levels
UNION ALL
SELECT tenant_id, 'unit:'||(organisation_id::text||':'||id)::text AS entity_key, 'unit'::text AS entity_type, name AS label, (NULL)::uuid AS site_id, (NULL)::text AS lifecycle, (NULL)::text AS evidence_state, jsonb_build_object('code',code,'level_id',level_id) AS attributes FROM siteatlas.estate_units
UNION ALL
SELECT tenant_id, 'area:'||(id)::text AS entity_key, 'area'::text AS entity_type, name AS label, (site_id)::uuid AS site_id, (NULL)::text AS lifecycle, (NULL)::text AS evidence_state, jsonb_build_object('code',code,'kind',area_kind) AS attributes FROM siteatlas.areas
UNION ALL
SELECT tenant_id, 'equipment:'||(id)::text AS entity_key, 'equipment'::text AS entity_type, display_name AS label, (site_id)::uuid AS site_id, (NULL)::text AS lifecycle, (evidence_state)::text AS evidence_state, jsonb_build_object('code',equipment_code,'kind',equipment_kind) AS attributes FROM siteatlas.equipment
UNION ALL
SELECT tenant_id, 'product:'||(id)::text AS entity_key, 'product'::text AS entity_type, vendor||' '||family||' '||model AS label, (NULL)::uuid AS site_id, ('reference')::text AS lifecycle, (NULL)::text AS evidence_state, jsonb_build_object('vendor',vendor,'family',family,'model',model,'category',category) AS attributes FROM siteatlas.technology_products
UNION ALL
SELECT tenant_id, 'deployment:'||(id)::text AS entity_key, 'deployment'::text AS entity_type, instance_code AS label, (site_id)::uuid AS site_id, (lifecycle)::text AS lifecycle, (assertion_status)::text AS evidence_state, jsonb_build_object('version',version) AS attributes FROM siteatlas.deployments
UNION ALL
SELECT tenant_id, 'case:'||(id)::text AS entity_key, 'case'::text AS entity_type, title AS label, (site_id)::uuid AS site_id, (NULL)::text AS lifecycle, (NULL)::text AS evidence_state, jsonb_build_object('state',state,'version',version,'case_number',case_number) AS attributes FROM execution.resolution_cases
UNION ALL
SELECT tenant_id, 'event:'||(id)::text AS entity_key, 'event'::text AS entity_type, condition_code AS label, (site_id)::uuid AS site_id, (NULL)::text AS lifecycle, (NULL)::text AS evidence_state, jsonb_build_object('qualification',qualification,'source_key',source_key,'external_event_id',external_event_id,'occurred_at',occurred_at,'received_at',received_at,'equipment_ref',equipment_ref) AS attributes FROM execution.source_events
UNION ALL
SELECT tenant_id,'node:'||id,'architecture_node',display_name,site_id,state,NULL::text,
 jsonb_build_object('kind',kind,'entity_kind',entity_kind,'classification',classification)
 FROM siteatlas.architecture_nodes
 WHERE (equipment_id IS NULL AND deployment_id IS NULL) OR (equipment_id IS NOT NULL AND deployment_id IS NOT NULL);
-- Preserve the graph node's own identity and state even when it aliases an asset/deployment.
CREATE VIEW canonical.node_aliases WITH (security_invoker=true) AS
SELECT tenant_id,id AS legacy_node_id,site_id,state,entity_kind,COALESCE(equipment_id,deployment_id) AS entity_id,display_name,
 CASE WHEN equipment_id IS NOT NULL AND deployment_id IS NULL THEN 'equipment:'||equipment_id
      WHEN deployment_id IS NOT NULL AND equipment_id IS NULL THEN 'deployment:'||deployment_id
      ELSE 'node:'||id END AS entity_key
FROM siteatlas.architecture_nodes;
CREATE VIEW canonical.graph_relationships WITH (security_invoker=true) AS
SELECT e.*,a.entity_key AS from_key,b.entity_key AS to_key,a.state AS from_state,b.state AS to_state
FROM siteatlas.architecture_edges e
JOIN canonical.node_aliases a ON a.tenant_id=e.tenant_id AND a.legacy_node_id=e.from_node_id
JOIN canonical.node_aliases b ON b.tenant_id=e.tenant_id AND b.legacy_node_id=e.to_node_id;
CREATE VIEW canonical.relationships WITH (security_invoker=true) AS
SELECT e.tenant_id,'edge:'||e.id AS relationship_key, e.from_key,e.to_key,
 e.relation_type, e.site_id, e.state AS lifecycle, e.assertion_status AS evidence_state,
 e.valid_from,e.valid_until,e.created_by AS recorded_by,e.evidence_ref,e.confidence,
 jsonb_build_object('legacy_from_node',e.from_node_id,'legacy_to_node',e.to_node_id,
 'from_state',e.from_state,'to_state',e.to_state) AS attributes
FROM canonical.graph_relationships e
UNION ALL
SELECT tenant_id,'org-industry:'||(id)::text,'organisation:'||id,'industry:'||industry_id,'BELONGS_TO',(NULL)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.estate_organisations WHERE TRUE
UNION ALL
SELECT tenant_id,'unit-org:'||(organisation_id||':'||id)::text,'unit:'||organisation_id||':'||id,'organisation:'||organisation_id,'BELONGS_TO',(NULL)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.estate_units WHERE TRUE
UNION ALL
SELECT tenant_id,'unit-level:'||(organisation_id||':'||id)::text,'unit:'||organisation_id||':'||id,'level:'||organisation_id||':'||level_id,'CLASSIFIED_AS',(NULL)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.estate_units WHERE TRUE
UNION ALL
SELECT tenant_id,'unit-parent:'||(organisation_id||':'||id)::text,'unit:'||organisation_id||':'||id,'unit:'||organisation_id||':'||parent_id,'PART_OF',(NULL)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.estate_units WHERE parent_id IS NOT NULL
UNION ALL
SELECT tenant_id,'site-org:'||(site_id)::text,'site:'||site_id,'organisation:'||organisation_id,'BELONGS_TO',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.estate_site_assignments WHERE TRUE
UNION ALL
SELECT tenant_id,'site-unit:'||(site_id)::text,'site:'||site_id,'unit:'||organisation_id||':'||unit_id,'PART_OF',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.estate_site_assignments WHERE unit_id IS NOT NULL
UNION ALL
SELECT tenant_id,'area-site:'||(id)::text,'area:'||id,'site:'||site_id,'LOCATED_AT',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.areas WHERE TRUE
UNION ALL
SELECT tenant_id,'area-parent:'||(id)::text,'area:'||id,'area:'||parent_id,'PART_OF',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.areas WHERE parent_id IS NOT NULL
UNION ALL
SELECT tenant_id,'equipment-area:'||(id)::text,'equipment:'||id,'area:'||area_id,'LOCATED_AT',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.equipment WHERE TRUE
UNION ALL
SELECT tenant_id,'deployment-site:'||(id)::text,'deployment:'||id,'site:'||site_id,'LOCATED_AT',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.deployments WHERE TRUE
UNION ALL
SELECT tenant_id,'deployment-area:'||(id)::text,'deployment:'||id,'area:'||area_id,'LOCATED_AT',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.deployments WHERE area_id IS NOT NULL
UNION ALL
SELECT tenant_id,'deployment-equipment:'||(id)::text,'deployment:'||id,'equipment:'||equipment_id,'ASSOCIATED_WITH',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.deployments WHERE equipment_id IS NOT NULL
UNION ALL
SELECT tenant_id,'deployment-product:'||(id)::text,'deployment:'||id,'product:'||product_id,'INSTANCE_OF',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM siteatlas.deployments WHERE TRUE
UNION ALL
SELECT tenant_id,'case-site:'||(id)::text,'case:'||id,'site:'||site_id,'LOCATED_AT',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM execution.resolution_cases WHERE TRUE
UNION ALL
SELECT tenant_id,'event-site:'||(id)::text,'event:'||id,'site:'||site_id,'LOCATED_AT',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM execution.source_events WHERE TRUE
UNION ALL
SELECT tenant_id,'case-event:'||(case_id||':'||event_id)::text,'case:'||case_id,'event:'||event_id,'LINKED_EVENT',(site_id)::uuid,NULL::text,NULL::text,NULL::timestamptz,NULL::timestamptz,NULL::uuid,NULL::text,NULL::text,'{}'::jsonb FROM execution.case_event_links WHERE TRUE
;
-- No grant beyond existing base-table privileges; not a public API or site authorization policy.
GRANT SELECT ON canonical.entities,canonical.node_aliases,canonical.graph_relationships,canonical.relationships TO operary_app;

-- Claims, decisions and observations are separate records, not mutually interchangeable.
CREATE VIEW canonical.evidence WITH (security_invoker=true) AS
SELECT a.tenant_id,'assertion:'||a.id AS evidence_key,'edge:'||a.edge_id AS subject_key,
 a.site_id,'relationship_claim'::text AS evidence_type,b.source_key,a.source_record_key,
 a.source_recorded_at AS source_time,a.created_at AS recorded_at,
 jsonb_build_object('field',a.field_name,'value',a.field_value,'source_class',b.source_class,
 'batch_key',b.batch_key,'payload_sha256',b.payload_sha256) AS attributes
FROM siteatlas.relationship_assertions a JOIN siteatlas.evidence_batches b
 ON b.tenant_id=a.tenant_id AND b.id=a.batch_id
UNION ALL
SELECT tenant_id,'revision:'||id,'case:'||case_id,site_id,'case_evidence',NULL,NULL,NULL,recorded_at,
 jsonb_build_object('kind',evidence_type,'reference',evidence_ref,'summary',summary,
 'revision_of',revision_of,'actor_id',actor_id,'work_item_id',work_item_id)
FROM execution.evidence_revisions
UNION ALL
SELECT o.tenant_id,'observation:'||o.id,'case:'||o.case_id,c.site_id,'external_observation',
 e.system_kind,e.external_record_ref,NULL,o.recorded_at,
 jsonb_build_object('obligation_id',o.obligation_id,'source_version',o.source_version,'status',o.status,'actor_id',o.actor_id)
FROM execution.obligation_observations o JOIN execution.resolution_cases c
 ON c.tenant_id=o.tenant_id AND c.id=o.case_id
JOIN execution.external_obligations e ON e.tenant_id=o.tenant_id AND e.id=o.obligation_id;
CREATE VIEW canonical.decisions WITH (security_invoker=true) AS
SELECT tenant_id,'relationship-review:'||id AS decision_key,'edge:'||edge_id AS subject_key,
 site_id,'relationship_review'::text AS decision_type,actor_id,action,reason,decided_at,
 jsonb_build_object('assertion_id',assertion_id,'field',field_name,'revision',revision) AS attributes
FROM siteatlas.relationship_review_decisions
UNION ALL
SELECT tenant_id,'case-review:'||id,'case:'||case_id,site_id,'case_review',reviewer_id,action,reason,decided_at,
 jsonb_build_object('policy_version',policy_version,'case_version',case_version)
FROM execution.verification_decisions;
GRANT SELECT ON canonical.evidence,canonical.decisions TO operary_app;
