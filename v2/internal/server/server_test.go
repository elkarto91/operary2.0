package server

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestHandler(logOutput io.Writer) http.Handler {
	return NewHandler(slog.New(slog.NewJSONHandler(logOutput, nil)))
}

func TestLiveness(t *testing.T) {
	var logs bytes.Buffer
	h := newTestHandler(&logs)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"status":"alive"`) {
		t.Fatal("missing status")
	}
	if w.Header().Get("X-Request-ID") == "" {
		t.Fatal("missing generated request ID")
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing security header")
	}
	if !strings.Contains(logs.String(), `"event"`) && !strings.Contains(logs.String(), `"msg":"http.request"`) {
		t.Fatal("missing structured request log")
	}
}

func TestReadinessFailsClosed(t *testing.T) {
	w := httptest.NewRecorder()
	newTestHandler(io.Discard).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 before dependency wiring, got %d", w.Code)
	}
	var body errorBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error != "dependencies_not_configured" || body.RequestID == "" {
		t.Fatalf("unhelpful error: %+v", body)
	}
}

func TestBusinessAPIsNotExposedBeforeIdentity(t *testing.T) {
	h := newTestHandler(io.Discard)
	for _, uri := range []string{
		"/api/v2/me",
		"/api/v2/sites",
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, uri, nil))
		if w.Code != http.StatusServiceUnavailable {
			t.Errorf("%s should fail closed without identity/DB, status %d", uri, w.Code)
		}
	}
}

func TestLogsOmitSensitiveRequestData(t *testing.T) {
	var logs bytes.Buffer
	h := newTestHandler(&logs)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v2/execution/cases?plant_ip=SECRET-PLANT-TOPOLOGY", nil)
	req.Header.Set("Authorization", "Bearer SECRET-TOKEN")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if strings.Contains(logs.String(), "SECRET") || strings.Contains(logs.String(), "plant_ip") {
		t.Fatal("sensitive request data leaked into logs")
	}
}

func TestRejectsUnimplementedMethods(t *testing.T) {
	w := httptest.NewRecorder()
	newTestHandler(io.Discard).ServeHTTP(w,
		httptest.NewRequest(http.MethodPost, "/healthz", strings.NewReader("{}")))
	if w.Code != http.StatusNotFound {
		t.Fatalf("unexpected method status %d", w.Code)
	}
}
