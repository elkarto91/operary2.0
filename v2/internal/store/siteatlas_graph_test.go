package store

import (
	"fmt"
	"testing"
)

func TestBoundGraphPreservesIdentityAndReportsPartial(t *testing.T) {
	nodes := make([]GraphNode, 501)
	for i := range nodes {
		nodes[i].ID = fmt.Sprintf("node-%03d", i)
	}
	hidden := GraphEdge{ID: "edge-hidden", From: nodes[0].ID, To: nodes[500].ID}
	shown := GraphEdge{ID: "edge-visible", From: nodes[0].ID, To: nodes[1].ID}
	view := GraphView{Nodes: nodes, Edges: []GraphEdge{hidden, shown}}
	boundGraph(&view)
	if !view.Partial || len(view.Nodes) != 500 || len(view.Edges) != 1 || view.Edges[0].ID != "edge-visible" {
		t.Fatalf("invalid partial graph: %t, %d, %v", view.Partial, len(view.Nodes), view.Edges)
	}
	expanded := GraphView{Nodes: []GraphNode{nodes[0], nodes[500]}, Edges: []GraphEdge{hidden}}
	boundGraph(&expanded)
	if expanded.Partial || len(expanded.Edges) != 1 || expanded.Edges[0].ID != "edge-hidden" {
		t.Fatal("edge identity lost in another scope")
	}
}
