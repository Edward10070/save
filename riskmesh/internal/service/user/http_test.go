package user

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

func TestHTTPBootstrapAndAdminLifecycle(t *testing.T) {
	repository := NewMemoryRepository()
	service := NewService(repository, repository, bus.NoopPublisher{})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := httpapi.NewMuxWithOpenAPISpec("user-service", "test", logger, nil, nil, openAPISpec)
	NewHTTPHandler(service, "bootstrap-secret").Register(mux)
	handler := httpapi.Handler(mux, logger)

	admin := doJSON(t, handler, http.MethodPost, "/api/v1/users", `{"username":"admin","accountType":"ADMIN","password":"admin-pass-123"}`, map[string]string{"X-Bootstrap-Token": "bootstrap-secret"})
	if admin.Code != http.StatusCreated {
		t.Fatalf("create bootstrap admin status=%d body=%s", admin.Code, admin.Body.String())
	}
	var adminValue User
	if err := json.Unmarshal(admin.Body.Bytes(), &adminValue); err != nil {
		t.Fatalf("decode admin: %v", err)
	}

	normal := doJSON(t, handler, http.MethodPost, "/api/v1/users", `{"username":"alice","accountType":"NORMAL","password":"normal-pass-123"}`, map[string]string{"X-Actor-User-ID": adminValue.UserID})
	if normal.Code != http.StatusCreated {
		t.Fatalf("create normal status=%d body=%s", normal.Code, normal.Body.String())
	}
	var normalValue User
	if err := json.Unmarshal(normal.Body.Bytes(), &normalValue); err != nil {
		t.Fatalf("decode normal: %v", err)
	}

	permissions := doJSON(t, handler, http.MethodGet, "/api/v1/users/"+normalValue.UserID+"/permissions", "", map[string]string{"X-Actor-User-ID": adminValue.UserID})
	if permissions.Code != http.StatusOK || !strings.Contains(permissions.Body.String(), string(PermissionIMSingleSend)) {
		t.Fatalf("permissions status=%d body=%s", permissions.Code, permissions.Body.String())
	}

	unauthorized := doJSON(t, handler, http.MethodPost, "/api/v1/users", `{"username":"blocked","accountType":"NORMAL"}`, nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized create status=%d body=%s", unauthorized.Code, unauthorized.Body.String())
	}

	spec := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil)
	handler.ServeHTTP(spec, request)
	if spec.Code != http.StatusOK || !strings.Contains(spec.Body.String(), "RiskMesh User Service API") {
		t.Fatalf("openapi status=%d body=%s", spec.Code, spec.Body.String())
	}
}

func doJSON(t *testing.T, handler http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
