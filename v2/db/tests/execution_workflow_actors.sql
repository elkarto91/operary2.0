-- Additional synthetic actors to prove separation of duties and shift acceptance.
-- Must never be used as production identities.
INSERT INTO platform.actors(tenant_id,id,issuer,external_subject,display_name) VALUES
('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','a8888888-8888-4888-8888-888888888888',
 'https://identity.example.test/','reviewer','Synthetic independent quality reviewer'),
('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','a9999999-9999-4999-8999-999999999999',
 'https://identity.example.test/','handoff','Synthetic incoming shift administrator'),
('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','a7777777-7777-4777-8777-777777777778',
 'https://identity.example.test/','audit-only','Synthetic read-only compliance auditor');
INSERT INTO platform.memberships(tenant_id,actor_id,role_code) VALUES
('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','a8888888-8888-4888-8888-888888888888','quality'),
('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','a9999999-9999-4999-8999-999999999999','tenant_admin'),
('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa','a7777777-7777-4777-8777-777777777778','auditor');
