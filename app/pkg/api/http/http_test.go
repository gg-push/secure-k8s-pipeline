package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func TestVersionMiddleware(t *testing.T) {
	srv := NewMockServer()
	handler := versionMiddleware(http.HandlerFunc(srv.infoHandler))

	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Header().Get("X-API-Version") == "" {
		t.Error("X-API-Version response header not set by middleware")
	}
	if rr.Header().Get("X-API-Revision") == "" {
		t.Error("X-API-Revision response header not set by middleware")
	}
}

func TestErrorResponseStatusCode(t *testing.T) {
	srv := NewMockServer()
	span := trace.NewNoopTracerProvider().Tracer("test")
	_, s := span.Start(t.Context(), "test")
	defer s.End()

	req, _ := http.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	srv.ErrorResponse(rr, req, s, "unauthorized", http.StatusUnauthorized)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("got HTTP status %d, want %d", rr.Code, http.StatusUnauthorized)
	}
}
