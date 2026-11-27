-- PR-05 disposable CI identities; never deploy as customer data.
INSERT INTO platform.actors(tenant_id,id,issuer,external_subject,display_name)
VALUES
('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','a5555555-5555-4555-8555-555555555555',
 'https://identity.example.test/','operator','Synthetic FMCG Catalogue Admin'),
('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','b6666666-6666-4666-8666-666666666666',
 'https://identity.example.test/','operator','Synthetic FMCG Site Admin');
INSERT INTO platform.memberships(tenant_id,actor_id,role_code) VALUES
('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','a5555555-5555-4555-8555-555555555555','tenant_admin'),
('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','b6666666-6666-4666-8666-666666666666','site_admin');
INSERT INTO platform.site_grants(tenant_id,actor_id,site_id,role_code)
VALUES('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb','b6666666-6666-4666-8666-666666666666',
 'b2222222-2222-4222-8222-222222222222','site_admin');
