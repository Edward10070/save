package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/riskmesh/riskmesh/pkg/observability"
)

func TestBaseRoutesReadinessSwaggerAndRequestID(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	readinessErr := errors.New("dependency unavailable")
	var requestID string
	mux := NewMuxWithOpenAPISpec("unit-service", "v1", logger, func(_ context.Context) error { return readinessErr }, func(mux *http.ServeMux) {
		mux.HandleFunc("GET /test-request", func(w http.ResponseWriter, r *http.Request) {
			requestID = observability.RequestID(r.Context())
			JSON(w, http.StatusOK, map[string]string{"ok": "true"})
		})
	}, []byte("openapi: 3.0.0"))
	handler := Handler(mux, logger)

	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Header().Get("X-Request-ID") == "" || !strings.Contains(response.Body.String(), "unit-service") {
		t.Fatalf("health response status=%d headers=%v body=%s", response.Code, response.Header(), response.Body.String())
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if response.Code != http.StatusServiceUnavailable || !strings.Contains(response.Body.String(), "not_ready") {
		t.Fatalf("ready response status=%d body=%s", response.Code, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/test-request", nil)
	request.Header.Set("X-Request-ID", "provided-id")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Header().Get("X-Request-ID") != "provided-id" || requestID != "provided-id" {
		t.Fatalf("request id propagation failed: header=%q context=%q", response.Header().Get("X-Request-ID"), requestID)
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil))
	if response.Code != http.StatusOK || response.Body.String() != "openapi: 3.0.0" {
		t.Fatalf("openapi response status=%d body=%q", response.Code, response.Body.String())
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "SwaggerUIBundle") {
		t.Fatalf("swagger response status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestHTTPHelpers(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if request.Method != http.MethodGet {
		t.Fatal("request helper setup failed")
	}
	if !IsNotFound(ErrNotFound) || !IsNotFound(context.Canceled) || IsNotFound(errors.New("other")) {
		t.Fatal("not-found classification is incorrect")
	}

	response := httptest.NewRecorder()
	JSONError(response, http.StatusBadRequest, "bad_request", "invalid input")
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "bad_request") || !strings.Contains(response.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("json error status=%d headers=%v body=%s", response.Code, response.Header(), response.Body.String())
	}
}

func TestHandlerWithCORSAllowsBrowserDevelopmentAndExactOrigins(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /value", func(w http.ResponseWriter, _ *http.Request) { JSON(w, http.StatusOK, map[string]bool{"ok": true}) })
	handler := HandlerWithCORS(mux, logger, "http://127.0.0.1:5173,http://localhost:5173")

	preflight := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodOptions, "/value", nil)
	request.Header.Set("Origin", "http://127.0.0.1:5173")
	handler.ServeHTTP(preflight, request)
	if preflight.Code != http.StatusNoContent || preflight.Header().Get("Access-Control-Allow-Origin") != "http://127.0.0.1:5173" {
		t.Fatalf("preflight status=%d headers=%v", preflight.Code, preflight.Header())
	}

	response := httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/value", nil)
	request.Header.Set("Origin", "http://evil.example")
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("disallowed origin status=%d headers=%v", response.Code, response.Header())
	}
}
