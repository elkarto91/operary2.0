package server

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/elkarto91/operary2.0/v2/internal/identity"
	"github.com/elkarto91/operary2.0/v2/internal/store"
)

type graphNavigationService interface {
	GraphNavigate(context.Context, identity.Principal, string, string, store.GraphNavigationQuery) (store.GraphNavigationResult, error)
}

func installGraphNavigationRoutes(mux *http.ServeMux, v *identity.Verifier, db ReadStore, log *slog.Logger) {
	service, ok := db.(graphNavigationService)
	if !ok {
		return
	}
	mux.HandleFunc("GET /api/v2/siteatlas/sites/{siteID}/graph/explore", func(w http.ResponseWriter, r *http.Request) {
		securedLandscape(w, r, v, log, func(ctx context.Context, p identity.Principal, t, id string) (any, error) {
			q := r.URL.Query()
			allowed := map[string]bool{"root": true, "direction": true, "relation": true, "search": true, "entity_kind": true, "domain": true, "limit": true, "edge_limit": true, "node_cursor": true, "edge_cursor": true}
			for key, values := range q {
				if !allowed[key] || len(values) != 1 {
					return nil, store.ErrBadInput
				}
			}
			limit, edgeLimit := 0, 0
			var err error
			if q.Has("limit") {
				limit, err = strconv.Atoi(q.Get("limit"))
				if err != nil || limit < 1 {
					return nil, store.ErrBadInput
				}
			}
			if q.Has("edge_limit") {
				edgeLimit, err = strconv.Atoi(q.Get("edge_limit"))
				if err != nil || edgeLimit < 1 {
					return nil, store.ErrBadInput
				}
			}
			return service.GraphNavigate(ctx, p, t, id, store.GraphNavigationQuery{
				Root: q.Get("root"), Direction: q.Get("direction"), Relation: q.Get("relation"), Search: q.Get("search"), EntityKind: q.Get("entity_kind"), Domain: q.Get("domain"), Limit: limit, EdgeLimit: edgeLimit, NodeCursor: q.Get("node_cursor"), EdgeCursor: q.Get("edge_cursor"),
			})
		})
	})
}
