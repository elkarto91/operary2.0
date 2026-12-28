//go:build integration

package server

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/elkarto91/operary2.0/v2/internal/store"
)

func TestCanonicalExplorerOnPostgreSQL(t *testing.T) {
	dsn := os.Getenv("OPERARY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL and canonical_explorer_fixture.sql")
	}
	db, err := store.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	verifier, token := verifierAndToken(t)
	h := NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard, nil)), verifier, db)
	const tenantA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	const tenantB = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	const prefix = "/api/v2/canonical/explorer/"
	call := func(method, path, tenant, auth string, body any, want int) string {
		t.Helper()
		raw, _ := json.Marshal(body)
		if body == nil {
			raw = nil
		}
		req := httptest.NewRequest(method, prefix+path, bytes.NewReader(raw))
		req.Header.Set("X-Operary-Tenant", tenant)
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: expected %d, got %d %s", method, path, want, res.Code, res.Body.String())
		}
		return res.Body.String()
	}
	call("GET", "batches", tenantA, "", nil, 401)
	for _, path := range []string{"batches", "live", "sources?batch=explorer-other-tenant", "records?batch=explorer-other-tenant&kind=entity", "record?batch=explorer-other-tenant&kind=entity&key=ref%3Aother", "reviews?batch=explorer-other-tenant"} {
		call("GET", path, tenantB, token, nil, 403)
	}
	call("POST", "reviews?batch=explorer-other-tenant", tenantB, token, map[string]any{"action": "acknowledge_reference", "reason": "not authorized", "expected_revision": 0}, 403)
	batches := call("GET", "batches?q=explorer", tenantA, token, nil, 200)
	if strings.Contains(batches, "explorer-other-tenant") || !strings.Contains(batches, "explorer-v1") {
		t.Fatal("tenant boundary or fixture mismatch", batches)
	}
	call("GET", "sources?batch=explorer-other-tenant", tenantA, token, nil, 404)
	source := call("GET", "sources?batch=explorer-v1", tenantA, token, nil, 200)
	if !strings.Contains(source, "https://example.invalid/source") {
		t.Fatal("source provenance missing", source)
	}
	first := call("GET", "records?batch=explorer-v1&kind=entity&limit=1", tenantA, token, nil, 200)
	var page store.ExplorerPage
	if err := json.Unmarshal([]byte(first), &page); err != nil || len(page.Records) != 1 || page.Next == "" {
		t.Fatal("invalid bounded page", first)
	}
	next := call("GET", "records?batch=explorer-v1&kind=entity&limit=1&after="+page.Next, tenantA, token, nil, 200)
	if next == first {
		t.Fatal("cursor replay")
	}
	call("GET", "records?batch=explorer-v1&kind=entity&limit=51", tenantA, token, nil, 422)
	d := call("GET", "record?batch=explorer-v1&kind=entity&key=ref%3Alarge", tenantA, token, nil, 200)
	if !strings.Contains(d, `"attributes_omitted":true`) || len(d) > 2000 {
		t.Fatal("large attr preview unbounded", len(d))
	}
	link := call("GET", "record?batch=explorer-v1&kind=relationship&key=ref%3Alink", tenantA, token, nil, 200)
	if !strings.Contains(link, "ref:one") || !strings.Contains(link, "ref:two") {
		t.Fatal("link endpoint lineage missing", link)
	}
	match := call("GET", "compare?batch=explorer-v1&compare_batch=explorer-v2&kind=entity&key=ref%3Aone", tenantA, token, nil, 200)
	if !strings.Contains(match, "exact_source_identity") || !strings.Contains(match, "motor changed") {
		t.Fatal("exact revision comparison failed", match)
	}
	nonmatch := call("GET", "compare?batch=explorer-v1&compare_batch=explorer-v2&kind=entity&key=ref%3Atwo", tenantA, token, nil, 200)
	if !strings.Contains(nonmatch, `"match":"unresolved"`) {
		t.Fatal("wrong record matched on label", nonmatch)
	}
	live := call("GET", "live?q=ref%3Aone", tenantA, token, nil, 200)
	if strings.Contains(live, "ref:one") {
		t.Fatal("staging promoted to domain register")
	}
	call("POST", "reviews?batch=explorer-v1", tenantA, token, map[string]any{"action": "acknowledge_reference", "reason": "missing revision"}, 422)
	input := map[string]any{"action": "acknowledge_reference", "reason": "Source inspected; reference only.", "expected_revision": 0}
	receipt := call("POST", "reviews?batch=explorer-v1", tenantA, token, input, 201)
	if !strings.Contains(receipt, `"revision":1`) || !strings.Contains(receipt, "a5555555-5555-4555-8555-555555555555") {
		t.Fatal("review receipt inaccurate", receipt)
	}
	call("POST", "reviews?batch=explorer-v1", tenantA, token, input, 409)
	input["expected_revision"] = 1
	input["action"] = "flag_for_correction"
	call("POST", "reviews?batch=explorer-v1", tenantA, token, input, 201)
	reviews := call("GET", "reviews?batch=explorer-v1", tenantA, token, nil, 200)
	if !strings.Contains(reviews, "acknowledge_reference") || !strings.Contains(reviews, "flag_for_correction") {
		t.Fatal("review history overwritten", reviews)
	}
}
