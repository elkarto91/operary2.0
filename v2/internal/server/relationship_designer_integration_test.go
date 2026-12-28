//go:build integration

package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/elkarto91/operary2.0/v2/internal/store"
)

func TestCanonicalRelationshipDesignerOnPostgreSQL(t *testing.T) {
	dsn := os.Getenv("OPERARY_TEST_DATABASE_URL")
	ownerDSN := os.Getenv("OPERARY_TEST_OWNER_DATABASE_URL")
	if dsn == "" || ownerDSN == "" {
		t.Skip("requires disposable migrated PostgreSQL and owner fixture connection")
	}
	const tenantA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	const tenantB = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	const siteA = "site:a1111111-1111-4111-8111-111111111111"
	const siteB = "site:b2222222-2222-4222-8222-222222222222"
	const areaA = "area:a94c6ca2-4444-4444-8444-444444444444"
	owner, err := sql.Open("postgres", ownerDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	_, err = owner.ExecContext(context.Background(), `
 INSERT INTO siteatlas.areas(tenant_id,site_id,id,code,name,area_kind)
 VALUES($1,$2,$3,'DEMO-DESIGNER-AREA','Synthetic designer area','packaging') ON CONFLICT DO NOTHING`, tenantA, strings.TrimPrefix(siteA, "site:"), strings.TrimPrefix(areaA, "area:"))
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	verifier, token := verifierAndToken(t)
	h := NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard, nil)), verifier, db)
	base := "/api/v2/canonical/designer"
	call := func(method, path, tenant string, body any, expected int) []byte {
		t.Helper()
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Operary-Tenant", tenant)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != expected {
			t.Fatalf("%s %s got %d wanted %d: %s", method, path, w.Code, expected, w.Body.String())
		}
		return w.Body.Bytes()
	}
	call("GET", base, tenantB, nil, 403)
	call("GET", base+"/endpoints", tenantB, nil, 403)
	endpointBody := call("GET", base+"/endpoints?kind=site", tenantA, nil, 200)
	if !bytes.Contains(endpointBody, []byte(siteA)) || bytes.Contains(endpointBody, []byte(siteB)) {
		t.Fatal("endpoint tenant boundary broken")
	}
	relationshipType := map[string]any{"kind": "relationship", "code": "DEMO_DESIGNER_REL", "label": "Synthetic interface", "description": "Test definition", "from_entity_type": "site", "to_entity_type": "area", "property_schema": []map[string]any{{"key": "encrypted", "label": "Encrypted", "kind": "boolean", "required": true}}, "expected_revision": 0}
	call("POST", base+"/types", tenantB, relationshipType, 403)
	call("POST", base+"/types", tenantA, relationshipType, 201)
	call("POST", base+"/types", tenantA, relationshipType, 409)
	relationshipType["expected_revision"] = 1
	relationshipType["label"] = "Synthetic interface revised"
	call("POST", base+"/types", tenantA, relationshipType, 201)
	payload := map[string]any{"type_code": "DEMO_DESIGNER_REL", "type_revision": 1, "from_key": siteA, "to_key": areaA, "direction": "directed", "design_state": "target", "purpose": "Validate canonical candidate", "protocol": "HTTPS", "payload": "Synthetic result", "frequency": "on event", "security_boundary": "Synthetic zone", "owner_ref": "demo team", "evidence_ref": "synthetic test", "valid_from": "2026-01-01T00:00:00Z", "valid_until": "2027-01-01T00:00:00Z", "properties": map[string]any{"encrypted": false}}
	call("POST", base+"/relationships", tenantB, payload, 403)
	payload["from_key"] = siteB
	call("POST", base+"/relationships", tenantA, payload, 422)
	payload["from_key"] = siteA
	payload["to_key"] = siteB
	call("POST", base+"/relationships", tenantA, payload, 422)
	payload["to_key"] = areaA
	payload["properties"] = map[string]any{"encrypted": "false"}
	call("POST", base+"/relationships", tenantA, payload, 422)
	payload["properties"] = map[string]any{}
	call("POST", base+"/relationships", tenantA, payload, 422)
	payload["properties"] = map[string]any{"encrypted": false}
	payload["evidence_state"] = "verified"
	call("POST", base+"/relationships", tenantA, payload, 422)
	delete(payload, "evidence_state")
	payload["valid_until"] = "2025-01-01T00:00:00Z"
	call("POST", base+"/relationships", tenantA, payload, 422)
	payload["valid_until"] = "2027-01-01T00:00:00Z"
	raw := call("POST", base+"/relationships", tenantA, payload, 201)
	var candidate struct {
		ID            string `json:"id"`
		Status        string `json:"status"`
		EvidenceState string `json:"evidence_state"`
		TypeRevision  int    `json:"type_revision"`
		FromLabel     string `json:"from_label"`
	}
	if err = json.Unmarshal(raw, &candidate); err != nil {
		t.Fatal(err)
	}
	if candidate.Status != "candidate" || candidate.EvidenceState != "unverified" || candidate.TypeRevision != 1 || candidate.FromLabel == "" {
		t.Fatalf("wrong candidate receipt %s", raw)
	}
	entityType := map[string]any{"kind": "entity", "code": "DEMO_DESIGNER_ENTITY", "label": "Synthetic entity type", "base_entity_type": "site", "property_schema": []any{}, "expected_revision": 0}
	call("POST", base+"/types", tenantA, entityType, 201)
	class := map[string]any{"type_code": "DEMO_DESIGNER_ENTITY", "type_revision": 1, "entity_key": siteA, "properties": map[string]any{}}
	call("POST", base+"/classifications", tenantA, class, 201)
	class["entity_key"] = areaA
	call("POST", base+"/classifications", tenantA, class, 422)
	workspace := call("GET", base, tenantA, nil, 200)
	if !bytes.Contains(workspace, []byte(candidate.ID)) || !bytes.Contains(workspace, []byte("DEMO_DESIGNER_ENTITY")) {
		t.Fatal("created candidates absent")
	}
	var count int
	if err = owner.QueryRow("SELECT count(*) FROM canonical.relationships WHERE tenant_id=$1 AND from_key=$2 AND to_key=$3", tenantA, siteA, areaA).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("proposal leaked into live canonical graph: %d", count)
	}
	// Direct runtime-role write with the *other* tenant context cannot leak or mutate.
	runtime, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	tx, err := runtime.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = tx.Exec("SELECT set_config('app.tenant_id',$1,true)", tenantB); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow("SELECT count(*) FROM canonical.relationship_candidates WHERE tenant_id=$1", tenantA).Scan(&count); err != nil || count != 0 {
		t.Fatal("candidate RLS leak", err, count)
	}
}
