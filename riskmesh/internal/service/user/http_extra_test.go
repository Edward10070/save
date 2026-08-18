package user

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

func TestHTTPUserReadUpdateRolesAndMessagingEndpoints(t *testing.T) {
	repository := NewMemoryRepository()
	service := NewService(repository, repository, bus.NoopPublisher{})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := httpapi.NewMux("user-service", "test", logger, nil, nil)
	NewHTTPHandler(service, "bootstrap").Register(mux)
	handler := httpapi.Handler(mux, logger)

	adminResponse := doJSON(t, handler, http.MethodPost, "/api/v1/users", `{"username":"admin","accountType":"ADMIN"}`, map[string]string{"X-Bootstrap-Token": "bootstrap"})
	if adminResponse.Code != http.StatusCreated {
		t.Fatalf("admin create status=%d body=%s", adminResponse.Code, adminResponse.Body.String())
	}
	admin := decodeHTTPUser(t, adminResponse.Body.Bytes())
	adminHeaders := map[string]string{"X-Actor-User-ID": admin.UserID}
	normalResponse := doJSON(t, handler, http.MethodPost, "/api/v1/users", `{"username":"alice","accountType":"NORMAL"}`, adminHeaders)
	if normalResponse.Code != http.StatusCreated {
		t.Fatalf("normal create status=%d body=%s", normalResponse.Code, normalResponse.Body.String())
	}
	normal := decodeHTTPUser(t, normalResponse.Body.Bytes())

	for _, item := range []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodGet, "/api/v1/users", "", http.StatusOK},
		{http.MethodGet, "/api/v1/users/" + normal.UserID, "", http.StatusOK},
		{http.MethodPatch, "/api/v1/users/" + normal.UserID, `{"displayName":"Alice Updated"}`, http.StatusOK},
		{http.MethodGet, "/api/v1/roles", "", http.StatusOK},
		{http.MethodPost, "/api/v1/roles", `{"name":"Ops","permissions":["user:read"]}`, http.StatusCreated},
	} {
		response := doJSON(t, handler, item.method, item.path, item.body, adminHeaders)
		if response.Code != item.want {
			t.Fatalf("%s %s status=%d want=%d body=%s", item.method, item.path, response.Code, item.want, response.Body.String())
		}
	}
	canMessage := doJSON(t, handler, http.MethodPost, "/api/v1/users/"+admin.UserID+"/can-message", `{"recipientUserId":"`+normal.UserID+`"}`, map[string]string{"X-Actor-User-ID": admin.UserID})
	if canMessage.Code != http.StatusOK || !strings.Contains(canMessage.Body.String(), `"allowed":true`) {
		t.Fatalf("can message status=%d body=%s", canMessage.Code, canMessage.Body.String())
	}
	disabled := doJSON(t, handler, http.MethodPost, "/api/v1/users/"+normal.UserID+"/disable", "", adminHeaders)
	if disabled.Code != http.StatusOK || !strings.Contains(disabled.Body.String(), "DISABLED") {
		t.Fatalf("disable status=%d body=%s", disabled.Code, disabled.Body.String())
	}
	invalidJSON := doJSON(t, handler, http.MethodPatch, "/api/v1/users/"+normal.UserID, "{", adminHeaders)
	if invalidJSON.Code != http.StatusBadRequest || !strings.Contains(invalidJSON.Body.String(), "invalid_json") {
		t.Fatalf("invalid patch status=%d body=%s", invalidJSON.Code, invalidJSON.Body.String())
	}
	unauthorized := doJSON(t, handler, http.MethodGet, "/api/v1/users", "", nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized list status=%d body=%s", unauthorized.Code, unauthorized.Body.String())
	}
}

func decodeHTTPUser(t *testing.T, data []byte) User {
	t.Helper()
	var value User
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("decode user: %v body=%s", err, data)
	}
	return value
}
