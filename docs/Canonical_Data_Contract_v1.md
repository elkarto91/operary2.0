# Operary canonical data contract v1

**Status:** proposed implementation increment; no production rollout is implied.  
**Authority:** existing SiteAtlas and Execution tables remain the source of truth during migration.

## Logical model

| Record | Identity and content | Authority |
|---|---|---|
| Entity | tenant, namespaced stable key, type, label, optional site scope, lifecycle, evidence status, extensible JSONB attributes | Current domain record or explicitly classified reference |
| Relationship | tenant, stable key, directional endpoint keys, controlled type, lifecycle, evidence status, validity, owner/recorder, reference, confidence, attributes | Declared relationship, not inferred causation |
| Graph node alias | tenant, legacy node UUID, canonical entity key, site, architecture state | Same entity can occur in separate architecture states; never collapse those states |
| Evidence | tenant, evidence key, subject key, source record, source time, receipt time, payload/reference and source classification | Immutable claim/observation; not permission to act |
| Decision | tenant, decision key, subject key, actor, action, reason, effective review time, evidence/policy revision | Existing authorized review; not equivalent to physical release |
| Import batch | tenant, externally chosen batch key, complete manifest, hash and receipt time | Staging only |
| Reference source | source ID scoped to batch, publication URL, exact revision and license, attribution | External reference; not installed inventory |

Identity is scoped by tenant, not label. Prefix legacy UUIDs by domain type; organisation-scoped unit and level records include the organisation UUID. Canonical IDs are stable strings, not automatically matched across sources. Product catalogues are references; deployments are separate instances. Never turn a missing operation, sensor or asset ID into an invented match. Use null for unknown fields, not “verified,” zero or an invented owner.

## Physical tables and migration

- **0021:** creates security-invoker read views `canonical.entities`, `canonical.node_aliases`, `canonical.graph_relationships`, `canonical.relationships`, `canonical.evidence`, `canonical.decisions`. Views project existing site, estate, area, equipment, products, deployments, graph, case/event, evidence and review records live. No copying, triggers or destructive changes to legacy models.
- **0022:** immutable `canonical.import_batches`, `reference_sources`, `reference_entities`, `reference_relationships`. Reference endpoints and source IDs are enforced with tenant + batch composite foreign keys. Imported items have no route to the installed inventory. Evidence and review fields from current operations remain governed by their original domain service.
- The existing graph read route uses the canonical graph views while retaining legacy IDs and site authorization. Limited responses expose `partial` and exclude edges lacking returned endpoints. This is a bounded preview, not a complete impact assessment. A pageable/path query with stable cursors is a later increment.
- The write routes and synthetic workbook importer are unchanged. The canonical projection reads legitimate new legacy writes automatically; it does not pretend to be a new CRUD API.

| Legacy source | Example key / mapping |
|---|---|
| platform.sites | site:<UUID> |
| estate_industries / organisations / levels / units | industry:<UUID>, organisation:<UUID>, level:<org UUID>:<UUID>, unit:<org UUID>:<UUID> |
| areas / equipment / technology_products / deployments | area:<UUID>, equipment:<UUID>, product:<UUID>, deployment:<UUID> |
| architecture_nodes | alias to equipment or deployment; ambiguous/unbound legacy node becomes node:<UUID> |
| architecture_edges | edge:<UUID>; preserve from/to legacy alias and state, relation type/evidence |
| resolution_cases / source_events | case:<UUID>, event:<UUID>; explicit existing link only |
| relationship_assertions / evidence_revisions / obligation_observations | assertion:, revision:, observation: |
| relationship_review_decisions / verification_decisions | relationship-review:, case-review: |

Generated containment and membership relations assert only the FK relationship, not verified physical data or a control path. Data types carry lifecycle and evidence fields without forcing the existing values into new fake categories. Scope completeness is distinct from verification and source freshness.

## Import contract

A **directory** contains exactly the three input files named below; additional files are not processed. UTF-8 JSON, JSONL, no duplicate JSON members, non-finite numbers or undeclared top-level fields. File limit 32 MiB each, maximum 100,000 entity and relationship rows each. Larger datasets must be intentionally sliced, preserving a coherent graph within each batch. No arbitrary local paths, URLs or SQL are executed by the importer.

`manifest.json`:
```json
{
  "contract_version": 1,
  "batch_key": "reference-fixture-v1",
  "classification": "REFERENCE_ONLY",
  "sources": {
    "source-a": {
      "title": "Synthetic Example",
      "url": "https://example.invalid/fixture",
      "revision": "1",
      "license": "synthetic",
      "attribution": "Operary example"
    }
  },
  "files": {
    "entities.jsonl": {"sha256": "<actual 64 lowercase hexadecimal characters>", "rows": 2},
    "relationships.jsonl": {"sha256": "<actual 64 lowercase hexadecimal characters>", "rows": 1}
  }
}
```

`entities.jsonl` (one object per line):
```jsonl
{"entity_key":"source-a:equipment-1","entity_type":"equipment","label":"Example pump","source_id":"source-a","source_record_key":"1","source_locator":"record 1","attributes":{"model":"illustrative"}}
{"entity_key":"source-a:application-1","entity_type":"application","label":"Example logger","source_id":"source-a","source_record_key":"2","source_locator":"record 2","attributes":{}}
```

`relationships.jsonl`:
```jsonl
{"relationship_key":"source-a:link-1","from_key":"source-a:equipment-1","to_key":"source-a:application-1","relation_type":"SENDS_DATA_TO","source_id":"source-a","source_record_key":"3","source_locator":"record 3","purpose":"Illustrative observation","protocol":null,"payload":null,"frequency":null,"owner_ref":null,"valid_from":null,"valid_until":null,"attributes":{}}
```

All example data above is synthetic; checksums are placeholders, so this illustrative manifest is deliberately not importable until computed. Required provenance fields: source ID, source record key, source locator. Source registry must include title, URL, revision, licence and attribution; label unknown terms honestly and review licensing before redistributing. Source record keys can repeat when representing different conceptual objects; stable entity and relationship keys must not repeat within a batch. Endpoint must exist in same batch; unresolved links are rejected, not manufactured. Relationship type and entity type have constrained syntax; semantics for each type and allowed attribute rules still require stewardship (no automatic equivalence or verification). Optional relation metadata stays null unless sourced.

Dry run (no database access):
```sh
python3 v2/scripts/import_reference.py /path/to/reference-bundle
```

After applying migration 0022 to a **disposable** PostgreSQL database, a database administrator can grant the NOLOGIN role `operary_reference_importer` to a dedicated, trusted import login. Never grant this to end users, the API login, or an untrusted client. This staging CLI is an administrative tool, not an authenticated multi-tenant web endpoint: its tenant selection is explicitly set by the trusted operator and RLS alone cannot constrain a privileged operator who may set that context. Use protected PG* connection settings, never credentials in source or argv.

```sh
python3 v2/scripts/import_reference.py /path/to/reference-bundle \
  --stage --tenant <disposable-tenant-uuid> --confirm-reference-only
```

The importer validates checksums, row counts, IDs, source registry, attributes object, endpoint references and date intervals before opening a transaction. A batch key + exact content digest is idempotent; a changed payload under the same key rejects atomically. A corrected source release uses a different batch key and explicit revision; previous records remain immutable. The CLI passes source content as base64-encoded JSON, not SQL delimiters. No direct ingestion of the granular kit or a real plant workbook is claimed: map the source tables explicitly into this contract first, with no cross-source joins based only on names. Keep source files and customer data outside public git.

## Rollout sequence and gates

1. **Expand (this change):** apply existing migrations plus 0021–0022 on empty and populated disposable databases; validate old schema checksums, entity keys, graph aliases, no orphan projected relationships, idempotent staging and tenant isolation. No production cutover.
2. **Adopt (this change, one read route):** legacy graph stays compatible, now uses canonical views and marks partial previews. Validate the current authenticated app path. Existing writes remain in original tables. Continue site-scoped authorization; RLS is a tenant boundary, not a replacement for site and role checks.
3. **Next:** convert a single licensed reference slice to the v1 contract; trial import under dedicated account, compare complete source counts, verify provenance and no accidental inventory promotion; grant explicit steward review with separate decisions. Add complete scoped graph paging and type-specific schemas.
4. **Then:** adopt canonical reads for estate and evidence views, measuring join cost and parity per bounded site. Add versioned canonical write model only with explicit endpoint, owner, authority and provenance constraints. Migrate one domain's write authority at a time using transactional writes or CDC plus reconciliation; never operate two master copies.
5. **Contract:** only after backup/restore rehearsal, cross-tenant tests, record/link parity, operational rollout and authorized acceptance, retire superseded compatibility paths. No legacy tables dropped in this change. Roll back application binaries first; retain additive migrations and reference history. Restore a tested backup only as controlled recovery, not as a casual rollback of shared data.

Telemetry belongs in existing historian or file-based analytical storage; source measurements and raw documents are preserved via references, source IDs and checksums. New source contracts for measurements and governed review need explicit quantity/unit/time, retention and authority. Do not connect to live OT or send commands through the reference importer.

### DEXPI reference slice adapter

If you have the separately delivered granular open-data kit, the following command maps its **pinned DEXPI reference slice only** (objects, nested properties, explicit references and containment) into the v1 bundle. Source data is not included in this repository.

```sh
python3 v2/scripts/prepare_dexpi_reference.py /path/to/Operary_Open_Data_Kit /path/to/new-dexpi-bundle
python3 v2/scripts/import_reference.py /path/to/new-dexpi-bundle
```

The adapter retains source object IDs, property occurrences, source blob and attribution, and labels reference edges as REFERENCES rather than operational or hydraulic dependencies. It does not infer installed assets. The resulting bundle remains outside the public repo.
