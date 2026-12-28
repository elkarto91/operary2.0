# Bounded graph navigation v1

The existing SiteAtlas graph preview and all write routes remain compatible. A distinct read-only route,
`GET /api/v2/siteatlas/sites/{siteID}/graph/explore`, explores explicit **site-scoped graph records**. It resolves the JWT actor and checks tenant-admin role and the existing synthetic site boundary on each request; tenant isolation stays enforced by PostgreSQL RLS. It is not a cross-site or estate-wide relationship editor.

## Contract

| Query | Meaning |
|---|---|
| None | First site anchor page; 20 anchor nodes and 25 touching relationships by default |
| `limit`, `edge_limit` | Independent page sizes 1–50 |
| `search` | Recorded graph display name substring, or exact node/entity UUID |
| `entity_kind` | equipment, deployment or architecture_node; filters anchors only |
| `domain` | equipment, ot, network, security, apps, data, ai, integration, infrastructure or other; maps recorded deployment category and filters anchors site-wide |
| `node_cursor` | Opaque continuation for the next anchor page, fixed query scope |
| `edge_cursor` | Opaque continuation for relationships touching the same anchor page |
| `root` | Stable legacy graph node UUID; query that node’s immediate neighborhood even outside the first page. Cannot be combined with anchor search/kind/domain/node cursor |
| `direction` | both (default), incoming, outgoing relative to anchors |
| `relation` | One supported relationship type; filters touching links |

Anchor IDs and the currently loaded relationship IDs are deterministically ordered by immutable UUID, not display name. Every returned edge has its original ID and references the same legacy node IDs; any endpoint outside the anchor page is loaded and returned, up to the bounded relationship allowance. A standalone architecture node retains its own identity. If a concurrently removed endpoint is unresolved, the edge remains in the result and the scope reports it. The returned other-endpoint records are not additional anchors. An edge touching two anchor pages can appear on both pages and should be reconciled by ID.

Response includes original graph fields and a `scope` describing anchor IDs, direction, type filter, requested limits, next cursors, remaining flags, unresolved endpoint count, `anchor_edges_complete` (the first and only edge page for these anchors and filter), and `site_complete` (unfiltered first site page contains all explicitly site-scoped nodes and links). `partial` is true for filtered, focused, continued or truncated scopes. It is still possible for a complete focused read to have zero links; that does not imply there is no site-wide dependency.

Cursors contain version, last UUID and a hash of the query and anchor context. They are not authorization tokens; they are validated and authorization is checked on every request. Changing site, tenant, direction, relation, root, search, page size or anchor context invalidates the prior cursor. Pages are live and not a frozen graph revision: concurrent graph changes can affect subsequent pages. Restart the scope after changes; use an explicitly versioned evidence snapshot for formal approval. Legacy graph records with no site binding are excluded rather than assumed part of a site.

## UI and assessment

Technology Relationships now provides site-wide label/ID search, anchor-kind, server-side domain and edge filters, separate previous/next node and relationship pages, scope refresh, and expansion of any loaded record into its server-resolved neighborhood. Existing architecture perspective remains a local view over the loaded scope; its counts do not prove global coverage. Very wide neighborhoods retain the register view rather than attempting an unreadable map.

The existing dependency impact route still accepts upstream/downstream and depths 1–4. It now queries the authorized stable root directly, not the old preview's first 500 nodes. Only DEPENDS_ON, SUPPORTS_OPERATION and HOSTS are traversed using the existing semantics (downstream follows incoming relation edges, upstream follows outgoing). CONNECTS_TO is not automatically a business dependency. Traversal examines at most 500 visited records and 1,000 matching edges, flags truncation and unverified evidence, and propagates the weaker confidence along the deterministic first path. “Complete” means the requested bounded depth was traversed in the recorded site graph, not real-world completeness or authority to change an asset.

Migration 0025 adds read-path indexes without rewriting prior migrations or data. Test coverage includes a disposable PostgreSQL fixture of 501 equal-label equipment nodes, a link to the final node, edge pagination, stable anchor keysets, directional focus, invalid/cross-scope cursors, role/tenant/anonymous access rejection, and an impact preview rooted outside the legacy page. No real company records are included.
