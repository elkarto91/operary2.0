// Package server provides a deliberately small, fail-closed HTTP transport.
// The initial foundation has no enabled business APIs or database dependencies.
package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"github.com/elkarto91/operary2.0/v2/internal/identity"
	"net/http"
	"strings"
	"time"
)

type errorBody struct {
	Error     string `json:"error"`
	RequestID string `json:"request_id"`
}

func NewHandler(logger *slog.Logger) http.Handler {
	return NewHandlerWithDependencies(logger,nil,nil)
}

func NewHandlerWithDependencies(logger *slog.Logger, verifier *identity.Verifier, database ReadStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"alive","service":"operary-v2"}`))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		// No false readiness: DB, auth, role grants and migrations are NOT integrated yet.
		if verifier==nil || database==nil || database.Ping(r.Context())!=nil {
			writeError(w, http.StatusServiceUnavailable, "dependencies_not_configured", requestID(r));return
		}
		w.Header().Set("Content-Type","application/json");w.WriteHeader(http.StatusOK);_,_ = w.Write([]byte(`{"status":"ready"}`))
	})
	installRoutes(mux,verifier,database,logger)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "route_not_found", requestID(r))
	})
	return requestMiddleware(logger, mux)
}

func writeError(w http.ResponseWriter, status int, code, id string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorBody{Error: code, RequestID: id})
}

type contextKey int

const requestIDKey contextKey = 1

func requestID(r *http.Request) string {
	v, _ := r.Context().Value(requestIDKey).(string)
	return v
}

type responseRecorder struct {
	http.ResponseWriter
	status int
}

func (w *responseRecorder) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *responseRecorder) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Fail safe without exposing a deterministic or user-controlled identifier.
		return "unavailable"
	}
	return hex.EncodeToString(b[:])
}

func requestMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := newRequestID()
		if len(id) == 0 {
			id = "unavailable"
		}
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		// Never log raw URLs, bodies, user headers, IPs, query parameters, tokens, or equipment identifiers.
		route := "unknown"
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/healthz":
			route = "/healthz"
		case r.Method == http.MethodGet && r.URL.Path == "/readyz":
			route = "/readyz"
		default:
			route = "unmatched"
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			route = "disabled_api"
		}
		// Explicit limit even on unimplemented endpoints; production API needs per-route limits.
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		r = r.WithContext(contextWithRequestID(r.Context(), id))
		out := &responseRecorder{ResponseWriter: w}
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error("http.panic", "request_id", id, "error_code", "UNHANDLED_PANIC", "stack", "omitted")
				if out.status == 0 {
					writeError(out, http.StatusInternalServerError, "internal_error", id)
				}
			}
			status := out.status
			if status == 0 {
				status = http.StatusOK
			}
			logger.Info("http.request", "request_id", id, "method", r.Method,
				"route", route, "status", status, "duration_ms", time.Since(start).Milliseconds())
		}()
		next.ServeHTTP(out, r)
	})
}
