# Canonical workspace — incremental implementation

This is the next stacked change after the canonical data contract. It is a development increment, not an approval to change a live plant or a complete enterprise deployment.

## What a practitioner can do

1. **Inspect the evidence.** From Data Explorer, inspect installed-record projections and separately inspect reference imports, publication revisions, declared relations and source provenance. Use the CLI to validate and stage the bundle before reviewing the reference data. An imported catalogue is not installed inventory. A review disposition applies to the source batch, not to a physical asset or production release.
2. **Design a relationship.** In Relationship Designer, define semantic types and document a candidate relationship between stable, existing canonical entity keys. Record why the relationship exists, what data moves, how it moves, frequency, security boundary, owner and the evidence/validity of the candidate. A candidate is not automatically a verified relationship or a control instruction.
3. **Explore the recorded graph.** From a site, use the architecture map to explore bounded node/relationship scopes. Keep stable legacy IDs, directed link semantics and site context. A missing result from a partial scope is not proof of absence. Use the explicit dependency-impact operation to assess a recorded dependency, not every connection.

The first three capabilities are deliberately separate actions with different authority. Source or candidate decisions cannot release a production case. Do not create links between independently published datasets based on matching labels or turn references into installed estate records.

## User and data boundaries

- The canonical explorer and relationship designer are restricted to tenant administrators by backend identity checks; hiding UI controls is not an access control.
- Existing SiteAtlas graph paths continue to enforce site authorization; graph scope/cursors must never widen access.
- Reference staging remains a controlled database/CLI operation, not a public file upload or unrestricted server-side URL fetch.
- The reference import contract remains v1. Source checksums and immutable source IDs are preserved. Unknown properties remain unknown.
- Authoring candidate semantic types and relationships is additive and separate from the existing operational graph. No new PLC control, bookings, automated production dispositions or external-system writes.
- Old authenticated API paths and existing table migrations remain compatible.

## Acceptance gates before integration

| Gate | Test |
|---|---|
| Upgrade | Prior 22 migrations retained byte-for-byte; apply the next numbered migrations to an empty and populated disposable PostgreSQL 16 database. |
| Tenant isolation | No tenant context returns no protected rows. Tenant A cannot read/write tenant B. Site administration is not tenant administration. |
| Source lineage | The stage retains exact imported record IDs, source revision and checksums. Reviewed content remains reference-only. |
| Candidate boundaries | A proposed relationship survives reload with stable identity and its metadata; rejects unresolved endpoints and type mismatch. No candidate appears as installed or enters current dependency traversal without an explicit, governed promotion design. |
| Graph scope | A 501-node fixture with an edge outside the initial scope is explicitly partial; stable ordering and continuation, no dangling rendered endpoint. Same relationship ID remains intact when expanded. |
| User entry point | Authenticated application navigation loads the explorer, designer, and site graph; denied actions report errors without showing stale data. |
| Regression | Existing Go, frontend and migration tests, full production build, and targeted authenticated API integration tests. |

## Remaining work

Production identity establishment, enterprise deployment authorization, finer-grained steward roles, explicit candidate promotion and supersession, domain-specific type schemas, site-specific curated reference pack imports, large-graph performance under measured load, and browser end-to-end automation belong in subsequent increments. Do not assert production readiness from this development release.

## Implementation references

- [Reference explorer](Canonical_Explorer_v1.md)
- [Relationship designer](Relationship_Designer_v1.md)
- [Graph navigation](Graph_Navigation_v1.md)

Local validation: disposable PostgreSQL 16.4 fresh and populated upgrade through migrations 0023–0025; 10 authenticated backend integration suites; Python migration/import tests; Go tests and Go vet; 27 frontend tests and production build. An interactive browser rehearsal used the actual local API with a synthetic signed identity: browsed the privately staged DEXPI reference (203 entities, 436 relationships), validated its three local files without an HTTP write, authored an unverified candidate through the designer, and expanded a graph focus. No live customer systems or data were involved. Local verification does not substitute for hosted CI or deployment-specific acceptance.
