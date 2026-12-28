package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/elkarto91/operary2.0/v2/internal/identity"
	"github.com/lib/pq"
)

// Graph navigation is a live, site-scoped query, never an authoritative snapshot.
// UUID order is stable across equal or changing labels; cursors are scope-bound,
// not credentials. Every request resolves identity, checks the synthetic site
// boundary and executes under tenant RLS.
type GraphNavigationQuery struct {
	Root       string
	Direction  string // both, incoming or outgoing (raw edge direction)
	Relation   string
	Search     string
	EntityKind string
	Domain     string
	Limit      int
	EdgeLimit  int
	NodeCursor string
	EdgeCursor string
}

type GraphNavigationScope struct {
	Mode                string   `json:"mode"`
	Direction           string   `json:"direction"`
	Relation            string   `json:"relation"`
	Search              string   `json:"search"`
	EntityKind          string   `json:"entity_kind"`
	Domain              string   `json:"domain"`
	Root                string   `json:"root"`
	AnchorIDs           []string `json:"anchor_ids"`
	NodeLimit           int      `json:"node_limit"`
	EdgeLimit           int      `json:"edge_limit"`
	NodesRemaining      bool     `json:"nodes_remaining"`
	EdgesRemaining      bool     `json:"edges_remaining"`
	NextNodeCursor      string   `json:"next_node_cursor,omitempty"`
	NextEdgeCursor      string   `json:"next_edge_cursor,omitempty"`
	AnchorEdgesComplete bool     `json:"anchor_edges_complete"`
	SiteComplete        bool     `json:"site_complete"`
	UnresolvedEndpoints int      `json:"unresolved_endpoints"`
}

type GraphNavigationResult struct {
	GraphView
	Scope GraphNavigationScope `json:"scope"`
}

type graphCursor struct {
	V    int    `json:"v"`
	Hash string `json:"hash"`
	Last string `json:"last"`
}

func graphScopeHash(parts ...string) string {
	// Marshal the ordered array to avoid ambiguity from user-chosen delimiters.
	encoded, _ := json.Marshal(parts)
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:])
}

func encodeGraphCursor(hash, last string) string {
	encoded, _ := json.Marshal(graphCursor{V: 1, Hash: hash, Last: last})
	return base64.RawURLEncoding.EncodeToString(encoded)
}

func decodeGraphCursor(raw, hash string) (string, error) {
	if raw == "" {
		return "", nil
	}
	if len(raw) > 512 {
		return "", ErrBadInput
	}
	encoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return "", ErrBadInput
	}
	var value graphCursor
	if err = json.Unmarshal(encoded, &value); err != nil || value.V != 1 || value.Hash != hash || !recordID.MatchString(value.Last) {
		return "", ErrBadInput
	}
	return value.Last, nil
}

func normalizeGraphNavigation(q GraphNavigationQuery) (GraphNavigationQuery, error) {
	if q.Direction == "" {
		q.Direction = "both"
	}
	if q.Limit == 0 {
		q.Limit = 20
	}
	if q.EdgeLimit == 0 {
		q.EdgeLimit = 25
	}
	q.Search = strings.TrimSpace(q.Search)
	q.Relation = strings.ToUpper(strings.TrimSpace(q.Relation))
	if q.Direction != "both" && q.Direction != "incoming" && q.Direction != "outgoing" {
		return q, ErrBadInput
	}
	if q.Relation != "" && !graphRelations[q.Relation] {
		return q, ErrBadInput
	}
	if q.EntityKind != "" && q.EntityKind != "equipment" && q.EntityKind != "deployment" && q.EntityKind != "architecture_node" {
		return q, ErrBadInput
	}
	if q.Domain != "" {
		allowed := map[string]bool{"equipment": true, "ot": true, "network": true, "security": true, "apps": true, "data": true, "ai": true, "integration": true, "infrastructure": true, "other": true}
		if !allowed[q.Domain] {
			return q, ErrBadInput
		}
	}
	if q.Limit < 1 || q.Limit > 50 || q.EdgeLimit < 1 || q.EdgeLimit > 50 || len(q.Search) > 160 {
		return q, ErrBadInput
	}
	if q.Root != "" {
		if !recordID.MatchString(q.Root) || q.NodeCursor != "" || q.Search != "" || q.EntityKind != "" || q.Domain != "" {
			return q, ErrBadInput
		}
	}
	return q, nil
}

// nodeAliases is deliberately not filtered to deployments/equipment: historical
// service or standalone nodes are valid graph endpoints. They retain legacy UUIDs.
const scopedNodeFields = `legacy_node_id::text,CASE WHEN entity_kind IN ('equipment','deployment') AND entity_id IS NOT NULL THEN entity_kind ELSE 'architecture_node' END,COALESCE(entity_id,legacy_node_id)::text,display_name,state`
const scopedNodeQuery = `SELECT ` + scopedNodeFields + ` FROM canonical.node_aliases WHERE tenant_id=$1::uuid AND site_id=$2::uuid`

func scanGraphNode(scanner interface{ Scan(...any) error }) (GraphNode, error) {
	var n GraphNode
	err := scanner.Scan(&n.ID, &n.EntityKind, &n.EntityID, &n.Label, &n.State)
	return n, err
}
func scopedGraphNode(ctx context.Context, tx *sql.Tx, tenant, site, id string) (GraphNode, error) {
	n, err := scanGraphNode(tx.QueryRowContext(ctx, scopedNodeQuery+` AND legacy_node_id=$3::uuid`, tenant, site, id))
	if errors.Is(err, sql.ErrNoRows) {
		return n, ErrNotFound
	}
	return n, err
}
func scopedGraphNodes(ctx context.Context, tx *sql.Tx, tenant, site string, ids []string) (map[string]GraphNode, error) {
	result := map[string]GraphNode{}
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := tx.QueryContext(ctx, scopedNodeQuery+` AND legacy_node_id=ANY($3::uuid[]) ORDER BY legacy_node_id`, tenant, site, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		n, e := scanGraphNode(rows)
		if e != nil {
			return nil, e
		}
		result[n.ID] = n
	}
	return result, rows.Err()
}

// queryScopeEdges retrieves touching edges regardless of whether their other
// endpoint was in the anchor page. It retains original stable edge IDs.
func queryScopeEdges(ctx context.Context, tx *sql.Tx, tenant, site string, ids []string, direction, relation, after string, limit int, dependenciesOnly bool) ([]GraphEdge, error) {
	edges := []GraphEdge{}
	if len(ids) == 0 {
		return edges, nil
	}
	// Direction and relation are normalized closed values before reaching this
	// method; all values, including cursor keys, remain parameterized.
	rows, err := tx.QueryContext(ctx, `SELECT id::text,from_node_id::text,to_node_id::text,relation_type,state,confidence,COALESCE(evidence_ref,''),assertion_status
 FROM canonical.graph_relationships
 WHERE tenant_id=$1::uuid AND site_id=$2::uuid
 AND (NULLIF($3,'') IS NULL OR id>NULLIF($3,'')::uuid)
 AND (($4 IN ('both','outgoing') AND from_node_id=ANY($5::uuid[]))
   OR ($4 IN ('both','incoming') AND to_node_id=ANY($5::uuid[])))
 AND ($6='' OR relation_type=$6)
 AND (NOT $7 OR relation_type IN ('DEPENDS_ON','SUPPORTS_OPERATION','HOSTS'))
 ORDER BY id LIMIT $8`, tenant, site, after, direction, pq.Array(ids), relation, dependenciesOnly, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var e GraphEdge
		if err = rows.Scan(&e.ID, &e.From, &e.To, &e.Relation, &e.State, &e.Confidence, &e.EvidenceRef, &e.Verification); err != nil {
			return nil, err
		}
		edges = append(edges, e)
	}
	return edges, rows.Err()
}

func (s *Store) GraphNavigate(ctx context.Context, p identity.Principal, tenant, site string, q GraphNavigationQuery) (GraphNavigationResult, error) {
	var err error
	q, err = normalizeGraphNavigation(q)
	if err != nil {
		return GraphNavigationResult{}, err
	}
	scopeHash := graphScopeHash(tenant, site, q.Root, q.Direction, q.Relation, q.Search, q.EntityKind, q.Domain, fmt.Sprint(q.Limit), fmt.Sprint(q.EdgeLimit))
	after, err := decodeGraphCursor(q.NodeCursor, graphScopeHash(scopeHash, "nodes"))
	if err != nil {
		return GraphNavigationResult{}, err
	}
	edgeHash := graphScopeHash(scopeHash, "edges", after)
	edgeAfter, err := decodeGraphCursor(q.EdgeCursor, edgeHash)
	if err != nil {
		return GraphNavigationResult{}, err
	}
	result := GraphNavigationResult{GraphView: GraphView{SiteID: site, Nodes: []GraphNode{}, Edges: []GraphEdge{}},
		Scope: GraphNavigationScope{Mode: "site_page", Direction: q.Direction, Relation: q.Relation, Search: q.Search, EntityKind: q.EntityKind, Domain: q.Domain, Root: q.Root, AnchorIDs: []string{}, NodeLimit: q.Limit, EdgeLimit: q.EdgeLimit}}
	err = s.withPrincipal(ctx, p, tenant, func(tx *sql.Tx, a Actor) error {
		if !isAdmin(a) {
			return ErrUnauthorised
		}
		if err := verifyFMCGSite(ctx, tx, tenant, site); err != nil {
			return err
		}
		if q.Root != "" {
			result.Scope.Mode = "focus"
			node, err := scopedGraphNode(ctx, tx, tenant, site, q.Root)
			if err != nil {
				return err
			}
			result.Nodes = append(result.Nodes, node)
		} else {
			// The domain classification mirrors the ordered UI domainFor mapping. It
			// uses the recorded deployment category, not a guessed product name.
			rows, err := tx.QueryContext(ctx, `WITH scoped AS (
    SELECT n.*, ' '||regexp_replace(lower(COALESCE(p.category,'')),'[^a-z0-9]+',' ','g')||' ' AS category_text
    FROM canonical.node_aliases n
    LEFT JOIN siteatlas.deployments d ON d.tenant_id=n.tenant_id AND d.site_id=n.site_id AND d.id=n.entity_id AND n.entity_kind='deployment'
    LEFT JOIN siteatlas.technology_products p ON p.tenant_id=d.tenant_id AND p.id=d.product_id
    WHERE n.tenant_id=$1::uuid AND n.site_id=$2::uuid
   ) SELECT `+scopedNodeFields+`
   FROM scoped
   WHERE (NULLIF($3,'') IS NULL OR legacy_node_id>NULLIF($3,'')::uuid)
   AND ($4='' OR strpos(lower(display_name),lower($4))>0 OR legacy_node_id::text=$4 OR entity_id::text=$4)
   AND ($5='' OR CASE WHEN entity_kind IN ('equipment','deployment') AND entity_id IS NOT NULL THEN entity_kind ELSE 'architecture_node' END=$5)
   AND ($6='' OR CASE
       WHEN entity_kind='equipment' AND entity_id IS NOT NULL THEN 'equipment'
       WHEN category_text ~ ' (ai|ml|machine learning|artificial intelligence|analytics|mlops) ' THEN 'ai'
       WHEN category_text ~ ' (security|firewall|identity|iam|edr|siem) ' THEN 'security'
       WHEN category_text ~ ' (network|switch|router|routing|wireless) ' THEN 'network'
       WHEN category_text ~ ' (integration|api|gateway|middleware|broker|esb) ' THEN 'integration'
       WHEN category_text ~ ' (data|historian|database|lakehouse|warehouse) ' THEN 'data'
       WHEN category_text ~ ' (ot|plc|scada|hmi|dcs|control|instrumentation|robotics) ' THEN 'ot'
       WHEN category_text ~ ' (application|applications|app|mes|erp|lims|wms) ' THEN 'apps'
       WHEN category_text ~ ' (infrastructure|server|backup|storage|compute|virtualization|virtualisation) ' THEN 'infrastructure'
       ELSE 'other' END=$6)
   ORDER BY legacy_node_id LIMIT $7`, tenant, site, after, q.Search, q.EntityKind, q.Domain, q.Limit+1)
			if err != nil {
				return err
			}
			for rows.Next() {
				n, e := scanGraphNode(rows)
				if e != nil {
					rows.Close()
					return e
				}
				result.Nodes = append(result.Nodes, n)
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				return err
			}
			if len(result.Nodes) > q.Limit {
				result.Scope.NodesRemaining = true
				result.Nodes = result.Nodes[:q.Limit]
				result.Scope.NextNodeCursor = encodeGraphCursor(graphScopeHash(scopeHash, "nodes"), result.Nodes[len(result.Nodes)-1].ID)
			}
		}
		seen := map[string]bool{}
		for _, n := range result.Nodes {
			result.Scope.AnchorIDs = append(result.Scope.AnchorIDs, n.ID)
			seen[n.ID] = true
		}

		// Only a bounded page of touching edges is fetched. Its endpoints are then
		// included with the same IDs even when outside the anchor page.
		edges, err := queryScopeEdges(ctx, tx, tenant, site, result.Scope.AnchorIDs, q.Direction, q.Relation, edgeAfter, q.EdgeLimit+1, false)
		if err != nil {
			return err
		}
		if len(edges) > q.EdgeLimit {
			result.Scope.EdgesRemaining = true
			edges = edges[:q.EdgeLimit]
			result.Scope.NextEdgeCursor = encodeGraphCursor(edgeHash, edges[len(edges)-1].ID)
		}
		ids := []string{}
		for _, e := range edges {
			for _, id := range []string{e.From, e.To} {
				if !seen[id] {
					seen[id] = true
					ids = append(ids, id)
				}
			}
		}
		nodes, err := scopedGraphNodes(ctx, tx, tenant, site, ids)
		if err != nil {
			return err
		}
		// Endpoint disappearance is possible in a live read; never suppress the
		// edge or imply completeness. Preserve the edge ID and mark unresolved.
		for _, id := range ids {
			if n, ok := nodes[id]; ok {
				result.Nodes = append(result.Nodes, n)
			} else {
				result.Scope.UnresolvedEndpoints++
			}
		}
		result.Edges = edges
		result.Scope.AnchorEdgesComplete = q.EdgeCursor == "" && !result.Scope.EdgesRemaining && result.Scope.UnresolvedEndpoints == 0
		result.Scope.SiteComplete = q.Root == "" && q.NodeCursor == "" && q.EdgeCursor == "" && q.Search == "" && q.EntityKind == "" && q.Domain == "" && q.Relation == "" && q.Direction == "both" && !result.Scope.NodesRemaining && result.Scope.AnchorEdgesComplete
		result.Partial = !result.Scope.SiteComplete
		return nil
	})
	return result, err
}
