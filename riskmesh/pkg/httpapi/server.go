package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/riskmesh/riskmesh/pkg/observability"
)

type Readiness func(context.Context) error
type Routes func(*http.ServeMux)

func NewMux(service, version string, logger *slog.Logger, readiness Readiness, routes Routes) *http.ServeMux {
	return NewMuxWithOpenAPISpec(service, version, logger, readiness, routes, openAPISpec)
}

func NewMuxWithOpenAPISpec(service, version string, logger *slog.Logger, readiness Readiness, routes Routes, spec []byte) *http.ServeMux {
	mux := http.NewServeMux()
	RegisterBaseRoutesWithOpenAPISpec(mux, service, version, readiness, spec)
	if routes != nil {
		routes(mux)
	}
	return mux
}

func RegisterBaseRoutes(mux *http.ServeMux, service, version string, readiness Readiness) {
	RegisterBaseRoutesWithOpenAPISpec(mux, service, version, readiness, openAPISpec)
}

func RegisterBaseRoutesWithOpenAPISpec(mux *http.ServeMux, service, version string, readiness Readiness, spec []byte) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		JSON(w, http.StatusOK, map[string]any{"status": "ok", "service": service, "version": version})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if readiness != nil {
			if err := readiness(r.Context()); err != nil {
				JSONError(w, http.StatusServiceUnavailable, "not_ready", err.Error())
				return
			}
		}
		JSON(w, http.StatusOK, map[string]any{"status": "ready", "service": service, "version": version})
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) {
		JSON(w, http.StatusOK, map[string]string{"service": service, "version": version})
	})
	RegisterSwaggerRoutesWithSpec(mux, spec)
}

func Handler(mux *http.ServeMux, logger *slog.Logger) http.Handler {
	return HandlerWithCORS(mux, logger, os.Getenv("HTTP_ALLOWED_ORIGINS"))
}

// HandlerWithCORS wraps the service mux with request IDs, access logging, and
// browser development CORS. An empty allow-list means any origin, which keeps
// the local GoLand/browser workflow zero-configuration. Production should set
// HTTP_ALLOWED_ORIGINS to a comma-separated exact-origin allow-list.
func HandlerWithCORS(mux *http.ServeMux, logger *slog.Logger, configuredOrigins string) http.Handler {
	allowedOrigins := splitOrigins(configuredOrigins)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := corsOrigin(r.Header.Get("Origin"), allowedOrigins)
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Actor-User-ID, X-Request-ID")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
			w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.NewString()
		}
		ctx := observability.WithRequestID(r.Context(), requestID)
		r = r.WithContext(ctx)
		w.Header().Set("X-Request-ID", requestID)
		started := time.Now()
		status := statusWriter{ResponseWriter: w, status: http.StatusOK}
		mux.ServeHTTP(&status, r)
		logger.InfoContext(ctx, "http_request", "method", r.Method, "path", r.URL.Path, "status", status.status, "duration_ms", time.Since(started).Milliseconds())
	})
}

func splitOrigins(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return []string{"*"}
	}
	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if origin := strings.TrimSpace(part); origin != "" {
			origins = append(origins, origin)
		}
	}
	if len(origins) == 0 {
		return []string{"*"}
	}
	return origins
}

func corsOrigin(requestOrigin string, allowedOrigins []string) string {
	requestOrigin = strings.TrimSpace(requestOrigin)
	if requestOrigin == "" {
		return ""
	}
	for _, allowed := range allowedOrigins {
		if allowed == "*" {
			return "*"
		}
		if allowed == requestOrigin {
			return requestOrigin
		}
	}
	return ""
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Hijack keeps WebSocket upgrades working through the request logging wrapper.
func (w *statusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("http hijacking is not supported")
	}
	return hijacker.Hijack()
}

func (w *statusWriter) ReadFrom(reader io.Reader) (int64, error) {
	if readerFrom, ok := w.ResponseWriter.(io.ReaderFrom); ok {
		return readerFrom.ReadFrom(reader)
	}
	return io.Copy(w.ResponseWriter, reader)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func JSONError(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func IsNotFound(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, ErrNotFound)
}

var ErrNotFound = errors.New("not found")
