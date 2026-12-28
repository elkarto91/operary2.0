package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/elkarto91/operary2.0/v2/internal/identity"
	"github.com/elkarto91/operary2.0/v2/internal/store"
)

type relationshipDesignerService interface {
	DesignerWorkspace(context.Context, identity.Principal, string) (json.RawMessage, error)
	DesignerEndpoints(context.Context, identity.Principal, string, string, string, string) (store.DesignerEndpointPage, error)
	CreateDesignerType(context.Context, identity.Principal, string, store.DesignerTypeInput) (json.RawMessage, error)
	CreateDesignerRelationship(context.Context, identity.Principal, string, store.DesignerRelationshipInput) (json.RawMessage, error)
	CreateDesignerClassification(context.Context, identity.Principal, string, store.DesignerClassificationInput) (json.RawMessage, error)
}

func decodeDesignerInput(raw []byte, out any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil {
		return store.ErrBadInput
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return store.ErrBadInput
	}
	return nil
}
func installRelationshipDesignerRoutes(mux *http.ServeMux, v *identity.Verifier, database ReadStore, logger *slog.Logger) {
	service, ok := database.(relationshipDesignerService)
	if !ok {
		return
	}
	const base = "/api/v2/canonical/designer"
	mux.HandleFunc("GET "+base, func(w http.ResponseWriter, r *http.Request) {
		securedLandscape(w, r, v, logger, func(ctx context.Context, p identity.Principal, tenant, _ string) (any, error) {
			return service.DesignerWorkspace(ctx, p, tenant)
		})
	})
	mux.HandleFunc("GET "+base+"/endpoints", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		securedLandscape(w, r, v, logger, func(ctx context.Context, p identity.Principal, tenant, _ string) (any, error) {
			return service.DesignerEndpoints(ctx, p, tenant, q.Get("q"), q.Get("kind"), q.Get("after"))
		})
	})
	mux.HandleFunc("POST "+base+"/types", func(w http.ResponseWriter, r *http.Request) {
		securedLandscapeWrite(w, r, v, logger, func(ctx context.Context, p identity.Principal, tenant, _ string, raw []byte) (any, error) {
			var in store.DesignerTypeInput
			if err := decodeDesignerInput(raw, &in); err != nil {
				return nil, err
			}
			return service.CreateDesignerType(ctx, p, tenant, in)
		})
	})
	mux.HandleFunc("POST "+base+"/relationships", func(w http.ResponseWriter, r *http.Request) {
		securedLandscapeWrite(w, r, v, logger, func(ctx context.Context, p identity.Principal, tenant, _ string, raw []byte) (any, error) {
			var in store.DesignerRelationshipInput
			if err := decodeDesignerInput(raw, &in); err != nil {
				return nil, err
			}
			return service.CreateDesignerRelationship(ctx, p, tenant, in)
		})
	})
	mux.HandleFunc("POST "+base+"/classifications", func(w http.ResponseWriter, r *http.Request) {
		securedLandscapeWrite(w, r, v, logger, func(ctx context.Context, p identity.Principal, tenant, _ string, raw []byte) (any, error) {
			var in store.DesignerClassificationInput
			if err := decodeDesignerInput(raw, &in); err != nil {
				return nil, err
			}
			return service.CreateDesignerClassification(ctx, p, tenant, in)
		})
	})
}
