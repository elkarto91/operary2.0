//go:build integration

package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/elkarto91/operary2.0/v2/internal/store"
)

// Disposable owner setup supplies 501 equal-label equipment nodes and two
// edge pages. API calls always use the ordinary authenticated runtime role.
func TestGraphNavigationOnPostgreSQL(t *testing.T) {
	dsn, ownerDSN := os.Getenv("OPERARY_TEST_DATABASE_URL"), os.Getenv("OPERARY_TEST_OWNER_DATABASE_URL")
	if dsn == "" || ownerDSN == "" {
		t.Skip("requires disposable runtime and owner database")
	}
	owner, err := sql.Open("postgres", ownerDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	runtime, err := store.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	tenant := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	var site, area string
	if err = owner.QueryRow(`INSERT INTO platform.sites(tenant_id,site_code,display_name) VALUES($1::uuid,$2,'Synthetic graph paging fixture') RETURNING id::text`, tenant, fmt.Sprintf("GRAPH-NAV-%d", time.Now().UnixNano())).Scan(&site); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// The isolated test site has no audit or business records. Remove only its fixture records.
		clean, err := sql.Open("postgres", ownerDSN)
		if err != nil {
			t.Error(err)
			return
		}
		defer clean.Close()
		for _, table := range []string{"siteatlas.architecture_edges", "siteatlas.architecture_nodes", "siteatlas.equipment", "siteatlas.areas", "siteatlas.site_profiles", "platform.sites"} {
			column := "site_id"
			if table == "platform.sites" {
				column = "id"
			}
			if _, err = clean.Exec("DELETE FROM "+table+" WHERE tenant_id=$1::uuid AND "+column+"=$2::uuid", tenant, site); err != nil {
				t.Error(err)
			}
		}
	})
	exec := func(stmt string, args ...any) {
		t.Helper()
		if _, err := owner.Exec(stmt, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO siteatlas.site_profiles(tenant_id,site_id) VALUES($1::uuid,$2::uuid)`, tenant, site)
	if err = owner.QueryRow(`INSERT INTO siteatlas.areas(tenant_id,site_id,code,name,area_kind) VALUES($1::uuid,$2::uuid,'PAGING-A','Synthetic area','production') RETURNING id::text`, tenant, site).Scan(&area); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO siteatlas.equipment(tenant_id,site_id,area_id,equipment_code,display_name,equipment_kind)
 SELECT $1::uuid,$2::uuid,$3::uuid,'PAGING-'||g,'Equal label','synthetic' FROM generate_series(1,501) g`, tenant, site, area)
	exec(`INSERT INTO siteatlas.architecture_nodes(tenant_id,site_id,equipment_id,entity_kind,kind,display_name,state)
 SELECT tenant_id,site_id,id,'equipment','physical','Equal label','current' FROM siteatlas.equipment WHERE tenant_id=$1::uuid AND site_id=$2::uuid`, tenant, site)
	var first, second, last string
	for _, v := range []struct {
		order  string
		offset int
		dst    *string
	}{{"ASC", 0, &first}, {"ASC", 1, &second}, {"DESC", 0, &last}} {
		if err = owner.QueryRow(`SELECT id::text FROM siteatlas.architecture_nodes WHERE tenant_id=$1::uuid AND site_id=$2::uuid ORDER BY id `+v.order+` OFFSET $3 LIMIT 1`, tenant, site, v.offset).Scan(v.dst); err != nil {
			t.Fatal(err)
		}
	}
	var farEdge string
	if err = owner.QueryRow(`INSERT INTO siteatlas.architecture_edges(tenant_id,site_id,from_node_id,to_node_id,relation_type,state,assertion_status)
 VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,'DEPENDS_ON','current','synthetic') RETURNING id::text`, tenant, site, first, last).Scan(&farEdge); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO siteatlas.architecture_edges(tenant_id,site_id,from_node_id,to_node_id,relation_type,state,assertion_status)
 VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,'CONNECTS_TO','current','synthetic')`, tenant, site, first, second)
	v, token := verifierAndToken(t)
	api := NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard, nil)), v, runtime)
	get := func(path, selectedTenant string, authenticated bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		if authenticated {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		r.Header.Set("X-Operary-Tenant", selectedTenant)
		res := httptest.NewRecorder()
		api.ServeHTTP(res, r)
		return res
	}
	prefix := "/api/v2/siteatlas/sites/" + site
	explore := prefix + "/graph/explore?"
	read := func(params string) store.GraphNavigationResult {
		t.Helper()
		res := get(explore+params, tenant, true)
		if res.Code != 200 {
			t.Fatalf("graph query failed: %d %s", res.Code, res.Body.String())
		}
		var data store.GraphNavigationResult
		if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		return data
	}
	page := read("limit=1&edge_limit=1")
	if !page.Partial || !page.Scope.NodesRemaining || !page.Scope.EdgesRemaining || len(page.Scope.AnchorIDs) != 1 || page.Scope.AnchorIDs[0] != first || len(page.Edges) != 1 || len(page.Nodes) != 2 {
		t.Fatalf("unexpected first scope %+v", page)
	}
	nextEdges := read("limit=1&edge_limit=1&edge_cursor=" + url.QueryEscape(page.Scope.NextEdgeCursor))
	if nextEdges.Scope.EdgesRemaining || len(nextEdges.Edges) != 1 || page.Edges[0].ID == nextEdges.Edges[0].ID {
		t.Fatalf("edge continuation failed %+v", nextEdges)
	}
	seenFar := false
	for _, p := range []store.GraphNavigationResult{page, nextEdges} {
		if p.Edges[0].ID == farEdge {
			for _, node := range p.Nodes {
				if node.ID == last {
					seenFar = true
				}
			}
		}
	}
	if !seenFar {
		t.Fatal("off-page endpoint or edge identity lost")
	}
	nextPage := read("limit=1&edge_limit=1&node_cursor=" + url.QueryEscape(page.Scope.NextNodeCursor))
	if len(nextPage.Scope.AnchorIDs) != 1 || nextPage.Scope.AnchorIDs[0] != second {
		t.Fatal("equal-name anchor order is unstable")
	}
	// Walk all 501 anchors using 50-record keyset pages; no repeats or omissions.
	seen := map[string]bool{}
	cursor := ""
	for i := 0; i < 12; i++ {
		p := read("limit=50&edge_limit=2&node_cursor=" + url.QueryEscape(cursor))
		for _, id := range p.Scope.AnchorIDs {
			if seen[id] {
				t.Fatal("repeated anchor")
			}
			seen[id] = true
		}
		if !p.Scope.NodesRemaining {
			break
		}
		cursor = p.Scope.NextNodeCursor
	}
	if len(seen) != 501 || !seen[last] {
		t.Fatalf("node paging omitted records; count %d", len(seen))
	}
	equipmentPage := read("domain=equipment&limit=2")
	if equipmentPage.Scope.Domain != "equipment" || len(equipmentPage.Scope.AnchorIDs) != 2 || equipmentPage.Scope.SiteComplete {
		t.Fatal("server-side domain filter failed")
	}
	otherPage := read("domain=network")
	if len(otherPage.Scope.AnchorIDs) != 0 || !otherPage.Scope.AnchorEdgesComplete || !otherPage.Partial {
		t.Fatal("empty domain incorrectly represented as complete site")
	}
	focus := read("root=" + last + "&direction=incoming&relation=DEPENDS_ON")
	if !focus.Partial || !focus.Scope.AnchorEdgesComplete || len(focus.Edges) != 1 || focus.Edges[0].ID != farEdge || len(focus.Nodes) != 2 {
		t.Fatalf("focus lost stable edge %+v", focus)
	}
	empty := read("root=" + last + "&direction=outgoing&relation=DEPENDS_ON")
	if !empty.Scope.AnchorEdgesComplete || empty.Scope.SiteComplete || !empty.Partial || len(empty.Edges) != 0 {
		t.Fatalf("scoped empty incorrectly presented as full site %+v", empty)
	}
	impact := get(prefix+"/impact?root="+last+"&direction=downstream&depth=2", tenant, true)
	var preview store.ImpactPreview
	if impact.Code != 200 || json.Unmarshal(impact.Body.Bytes(), &preview) != nil || len(preview.Affected) != 1 || preview.Affected[0].NodeID != first || !preview.Incomplete || preview.UnverifiedEdges != 1 {
		t.Fatalf("root outside old page impact failed: %d %s", impact.Code, impact.Body.String())
	}
	if r := get(explore+"limit=51", tenant, true); r.Code != 422 {
		t.Fatalf("invalid bound accepted %d", r.Code)
	}
	if r := get(explore+"limit=1&edge_limit=1&direction=incoming&node_cursor="+url.QueryEscape(page.Scope.NextNodeCursor), tenant, true); r.Code != 422 {
		t.Fatalf("cross-scope cursor accepted %d", r.Code)
	}
	if r := get(explore+"root="+last, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", true); r.Code != 403 {
		t.Fatalf("unauthorized graph read %d", r.Code)
	}
	if r := get(explore+"root="+last, tenant, false); r.Code != 401 {
		t.Fatalf("anonymous graph read %d", r.Code)
	}
}
