package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/elkarto91/operary2.0/v2/internal/identity"
	"github.com/elkarto91/operary2.0/v2/internal/store"
)

type estateService interface {
	Estate(context.Context, identity.Principal, string) (json.RawMessage, error)
	CreateEstateEntry(context.Context, identity.Principal, string, string, store.EstateEntryInput) (store.EstateEntryResult, error)
	AssignEstateSite(context.Context, identity.Principal, string, string, store.EstateSiteInput) (store.EstateEntryResult, error)
}

func installEstateRoutes(mux *http.ServeMux, verifier *identity.Verifier, database ReadStore, logger *slog.Logger) {
	estate, ok := database.(estateService)
	if !ok {
		return
	}
	mux.HandleFunc("GET /api/v2/siteatlas/estate", secureHandler(verifier, database, logger,
		func(ctx context.Context, principal identity.Principal, tenant string) (any, error) {
			return estate.Estate(ctx, principal, tenant)
		}))
	mux.HandleFunc("POST /api/v2/siteatlas/estate/{kind}", func(w http.ResponseWriter, r *http.Request) {
		securedLandscapeWrite(w, r, verifier, logger,
			func(ctx context.Context, principal identity.Principal, tenant, _ string, raw []byte) (any, error) {
				var input store.EstateEntryInput
				if err := json.Unmarshal(raw, &input); err != nil {
					return nil, store.ErrBadInput
				}
				return estate.CreateEstateEntry(ctx, principal, tenant, r.PathValue("kind"), input)
			})
	})
	mux.HandleFunc("PUT /api/v2/siteatlas/estate/sites/{siteID}", func(w http.ResponseWriter, r *http.Request) {
		securedLandscapeWrite(w, r, verifier, logger,
			func(ctx context.Context, principal identity.Principal, tenant, site string, raw []byte) (any, error) {
				var input store.EstateSiteInput
				if err := json.Unmarshal(raw, &input); err != nil {
					return nil, store.ErrBadInput
				}
				return estate.AssignEstateSite(ctx, principal, tenant, site, input)
			})
	})
}
