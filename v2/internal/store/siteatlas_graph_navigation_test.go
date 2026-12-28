package store

import "testing"

func TestGraphNavigationRejectsInvalidScopeAndCursor(t *testing.T) {
	cases := []GraphNavigationQuery{
		{Direction: "sideways"}, {Relation: "ARBITRARY"}, {EntityKind: "invalid"}, {Domain: "invalid"}, {Limit: 51}, {EdgeLimit: 51},
		{Root: "invalid"}, {Root: "a1111111-1111-4111-8111-111111111111", NodeCursor: "page"},
		{Root: "a1111111-1111-4111-8111-111111111111", Search: "filter"},
	}
	for _, q := range cases {
		if _, err := normalizeGraphNavigation(q); err == nil {
			t.Fatalf("invalid scope accepted: %+v", q)
		}
	}
	q, err := normalizeGraphNavigation(GraphNavigationQuery{})
	if err != nil || q.Limit != 20 || q.EdgeLimit != 25 || q.Direction != "both" {
		t.Fatal("bad navigation defaults")
	}
	key := "a1111111-1111-4111-8111-111111111111"
	scope := graphScopeHash("tenant-a", "site-a", "node")
	raw := encodeGraphCursor(scope, key)
	decoded, err := decodeGraphCursor(raw, scope)
	if err != nil || decoded != key {
		t.Fatal("cursor round trip failed")
	}
	if _, err := decodeGraphCursor(raw, graphScopeHash("tenant-a", "site-b", "node")); err == nil {
		t.Fatal("cursor scope mismatch accepted")
	}
	if _, err := decodeGraphCursor(raw+"!", scope); err == nil {
		t.Fatal("invalid cursor accepted")
	}
}

func TestImpactConfidenceDoesNotUpgradeAcrossUnverifiedPath(t *testing.T) {
	if weakerGraphConfidence("unknown", "high") != "unknown" || weakerGraphConfidence("medium", "low") != "low" || weakerGraphConfidence("high", "medium") != "medium" {
		t.Fatal("confidence incorrectly upgraded")
	}
}
