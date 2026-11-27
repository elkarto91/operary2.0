-- PR-05 SiteAtlas FMCG catalogue and hybrid-site slice.
-- Narrow application writes; do not grant direct access to other business domains.
GRANT USAGE ON SCHEMA siteatlas TO operary_app;
GRANT SELECT,INSERT ON siteatlas.industry_templates,siteatlas.site_types,
 siteatlas.site_type_versions,siteatlas.capabilities,
 siteatlas.site_profiles,siteatlas.site_capabilities TO operary_app;
GRANT SELECT ON siteatlas.technology_products,siteatlas.deployments TO operary_app;
GRANT INSERT ON platform.sites TO operary_app;
-- published definition is immutable, including by a buggy application role;
-- future changes are versioned via a new site_type_versions row.
CREATE OR REPLACE FUNCTION siteatlas.prevent_published_mutation() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' OR OLD.status='published' THEN
  RAISE EXCEPTION 'published site template definition is immutable';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER site_type_version_immutable
 BEFORE UPDATE OR DELETE ON siteatlas.site_type_versions
 FOR EACH ROW EXECUTE FUNCTION siteatlas.prevent_published_mutation();
CREATE TRIGGER industry_template_immutable
 BEFORE UPDATE OR DELETE ON siteatlas.industry_templates
 FOR EACH ROW EXECUTE FUNCTION siteatlas.prevent_published_mutation();
-- A site's capability must belong to its selected industry template.
-- This is enforced in the domain transaction (with future DB protection after
-- hybrid multi-template membership rules are defined).
