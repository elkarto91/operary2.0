package store

import (
	"context"
	"database/sql"

	"github.com/elkarto91/operary2.0/v2/internal/identity"
)

type ImpactFinding struct {
	NodeID     string `json:"node_id"`
	Label      string `json:"label"`
	Depth      int    `json:"depth"`
	Evidence   string `json:"evidence"`
	Confidence string `json:"confidence"`
}
type ImpactPreview struct {
	RootID          string          `json:"root_id"`
	Direction       string          `json:"direction"`
	MaxDepth        int             `json:"max_depth"`
	Affected        []ImpactFinding `json:"affected"`
	UnverifiedEdges int             `json:"unverified_edges"`
	Incomplete      bool            `json:"incomplete"`
}

// ImpactPreview walks from the authorized root, not from a display page. It
// examines only existing directed dependency semantics (never CONNECTS_TO).
// Results are limited to 500 visited records, 1000 examined edges, and depth
// 1–4; any truncation or unverified dependency makes the preview incomplete.
func (s *Store) ImpactPreview(ctx context.Context, p identity.Principal, tenant, site, root, direction string, depth int) (ImpactPreview, error) {
	if !recordID.MatchString(root) || depth < 1 || depth > 4 || (direction != "downstream" && direction != "upstream") {
		return ImpactPreview{}, ErrBadInput
	}
	out := ImpactPreview{RootID: root, Direction: direction, MaxDepth: depth, Affected: []ImpactFinding{}}
	err := s.withPrincipal(ctx, p, tenant, func(tx *sql.Tx, a Actor) error {
		if !isAdmin(a) {
			return ErrUnauthorised
		}
		if err := verifyFMCGSite(ctx, tx, tenant, site); err != nil {
			return err
		}
		if _, err := scopedGraphNode(ctx, tx, tenant, site, root); err != nil {
			return err
		}
		// Graph direction and dependency meaning are different: raw incoming
		// means "affected downstream" according to the existing impact contract.
		rawDirection := "outgoing"
		if direction == "downstream" {
			rawDirection = "incoming"
		}
		frontier := []string{root}
		visited := map[string]string{root: "high"}
		scanned := 0
		seenEdges := map[string]bool{}
		for level := 1; level <= depth && len(frontier) > 0; level++ {
			remaining := 1000 - scanned
			if remaining < 0 {
				remaining = 0
			}
			edges, err := queryScopeEdges(ctx, tx, tenant, site, frontier, rawDirection, "", "", remaining+1, true)
			if err != nil {
				return err
			}
			if len(edges) > remaining {
				out.Incomplete = true
				edges = edges[:remaining]
			}
			scanned += len(edges)
			nextIDs := []string{}
			// Lookup actual endpoint identities in one bounded query.
			requested := map[string]bool{}
			for _, edge := range edges {
				next := edge.To
				if direction == "downstream" {
					next = edge.From
				}
				if _, ok := visited[next]; !ok && !requested[next] {
					requested[next] = true
					nextIDs = append(nextIDs, next)
				}
			}
			nodes, err := scopedGraphNodes(ctx, tx, tenant, site, nextIDs)
			if err != nil {
				return err
			}
			following := []string{}
			for _, edge := range edges {
				if edge.Verification != "verified" && !seenEdges[edge.ID] {
					out.UnverifiedEdges++
					out.Incomplete = true
				}
				seenEdges[edge.ID] = true
				next, source := edge.To, edge.From
				if direction == "downstream" {
					next, source = edge.From, edge.To
				}
				if _, ok := visited[next]; ok {
					continue
				}
				node, ok := nodes[next]
				if !ok {
					out.Incomplete = true
					continue
				}
				if len(visited) >= 500 {
					out.Incomplete = true
					continue
				}
				confidence := edge.Confidence
				if edge.Verification != "verified" {
					confidence = "unknown"
				}
				confidence = weakerGraphConfidence(visited[source], confidence)
				visited[next] = confidence
				out.Affected = append(out.Affected, ImpactFinding{NodeID: next, Label: node.Label, Depth: level, Evidence: edge.EvidenceRef, Confidence: confidence})
				following = append(following, next)
			}
			frontier = following
		}
		return nil
	})
	return out, err
}

func weakerGraphConfidence(a, b string) string {
	rank := map[string]int{"unknown": 0, "low": 1, "medium": 2, "high": 3}
	if rank[a] <= rank[b] {
		if a == "" {
			return "unknown"
		}
		return a
	}
	return b
}
