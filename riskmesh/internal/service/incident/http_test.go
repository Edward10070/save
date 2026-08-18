package incident

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/riskmesh/riskmesh/internal/service/incident/store"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

func TestHTTPIncidentLifecycle(t *testing.T) {
	service := NewService(store.NewMemoryIncidentRepository(), bus.NoopPublisher{})
	mux := httpapi.NewMux("test", "test", nil, nil, nil)
	NewHTTPHandler(service).Register(mux)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/incidents", strings.NewReader(`{"type":"TEST","severity":"P2","title":"test incident"}`))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", response.Code, response.Body.String())
	}

	itemsRequest := httptest.NewRequest(http.MethodGet, "/api/v1/incidents", nil)
	itemsResponse := httptest.NewRecorder()
	mux.ServeHTTP(itemsResponse, itemsRequest)
	if itemsResponse.Code != http.StatusOK || !strings.Contains(itemsResponse.Body.String(), "test incident") {
		t.Fatalf("list status = %d, body = %s", itemsResponse.Code, itemsResponse.Body.String())
	}
}
