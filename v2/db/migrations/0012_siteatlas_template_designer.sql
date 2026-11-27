-- 0012 phase 13: governed tenant-defined industry template and archetype drafts.
-- Published definitions immutable; publishing draft uses explicit tenant-admin review.
GRANT UPDATE ON siteatlas.industry_templates,siteatlas.site_type_versions TO operary_app;
CREATE TABLE siteatlas.template_publications(
 tenant_id uuid NOT NULL REFERENCES platform.tenants(id),
 id uuid NOT NULL DEFAULT gen_random_uuid(),
 template_id uuid NOT NULL,
 actor_id uuid NOT NULL,
 action text NOT NULL CHECK(action IN ('create_draft','publish_template','publish_type')),
 subject_id uuid NOT NULL,
 occurred_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(tenant_id,id),
 FOREIGN KEY(tenant_id,template_id) REFERENCES siteatlas.industry_templates(tenant_id,id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES platform.actors(tenant_id,id)
);
CREATE TRIGGER template_pub_immutable BEFORE UPDATE OR DELETE ON siteatlas.template_publications
 FOR EACH ROW EXECUTE FUNCTION platform.reject_history_mutation();
ALTER TABLE siteatlas.template_publications ENABLE ROW LEVEL SECURITY;
ALTER TABLE siteatlas.template_publications FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON siteatlas.template_publications
 USING(tenant_id=platform.current_tenant_id())
 WITH CHECK(tenant_id=platform.current_tenant_id());
GRANT SELECT,INSERT ON siteatlas.template_publications TO operary_app;
