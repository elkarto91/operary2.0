package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/elkarto91/operary2.0/v2/internal/identity"
	"github.com/elkarto91/operary2.0/v2/internal/store"
)

type canonicalExplorerService interface {
	CanonicalExplorerRead(context.Context, identity.Principal, string, string, store.ExplorerQuery) (any, error)
	CanonicalReferenceReview(context.Context, identity.Principal, string, string, store.ReferenceReviewInput) (json.RawMessage, error)
}

func installCanonicalExplorerRoutes(mux *http.ServeMux, v *identity.Verifier, database ReadStore, logger *slog.Logger) {
	explorer, ok := database.(canonicalExplorerService)
	if !ok {
		return
	}
	for _, resource := range []string{"live", "batches", "sources", "records", "record", "compare", "reviews"} {
		resource := resource
		mux.HandleFunc("GET /api/v2/canonical/explorer/"+resource, func(w http.ResponseWriter, r *http.Request) {
			securedLandscape(w, r, v, logger, func(ctx context.Context, p identity.Principal, tenant, _ string) (any, error) {
				values := r.URL.Query()
				q := store.ExplorerQuery{Batch: values.Get("batch"), Kind: values.Get("kind"), After: values.Get("after"), Search: values.Get("q"), Key: values.Get("key"), CompareBatch: values.Get("compare_batch")}
				if values.Has("limit") {
					n, err := strconv.Atoi(values.Get("limit"))
					if err != nil || n < 1 || n > 50 {
						return nil, store.ErrBadInput
					}
					q.Limit = n
				}
				return explorer.CanonicalExplorerRead(ctx, p, tenant, resource, q)
			})
		})
	}
	mux.HandleFunc("POST /api/v2/canonical/explorer/reviews", func(w http.ResponseWriter, r *http.Request) {
		securedLandscapeWrite(w, r, v, logger, func(ctx context.Context, p identity.Principal, tenant, _ string, raw []byte) (any, error) {
			var body struct {
				Action           string `json:"action"`
				Reason           string `json:"reason"`
				ExpectedRevision *int   `json:"expected_revision"`
			}
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&body); err != nil {
				return nil, store.ErrBadInput
			}
			if err := dec.Decode(new(any)); err != io.EOF {
				return nil, store.ErrBadInput
			}
			if body.ExpectedRevision == nil {
				return nil, store.ErrBadInput
			}
			return explorer.CanonicalReferenceReview(ctx, p, tenant, r.URL.Query().Get("batch"), store.ReferenceReviewInput{Action: body.Action, Reason: body.Reason, ExpectedRevision: *body.ExpectedRevision})
		})
	})
}
