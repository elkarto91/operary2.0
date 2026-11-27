-- 0018: Strong case/work evidence provenance and same-site/same-case referential integrity.
ALTER TABLE execution.work_items ADD CONSTRAINT exec_work_same_case_unique UNIQUE(tenant_id,id,case_id);
ALTER TABLE execution.evidence_revisions ADD COLUMN site_id uuid;
UPDATE execution.evidence_revisions e SET site_id=c.site_id
 FROM execution.resolution_cases c WHERE c.tenant_id=e.tenant_id AND c.id=e.case_id;
ALTER TABLE execution.evidence_revisions ALTER COLUMN site_id SET NOT NULL;
ALTER TABLE execution.evidence_revisions ADD CONSTRAINT exec_evidence_case_same_site
 FOREIGN KEY(tenant_id,case_id,site_id)
 REFERENCES execution.resolution_cases(tenant_id,id,site_id);
ALTER TABLE execution.evidence_revisions ADD CONSTRAINT exec_evidence_work_same_case
 FOREIGN KEY(tenant_id,work_item_id,case_id)
 REFERENCES execution.work_items(tenant_id,id,case_id);
CREATE INDEX exec_evidence_work_idx ON execution.evidence_revisions(tenant_id,case_id,work_item_id);
