package risk

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/riskmesh/riskmesh/pkg/events"
)

func TestStateApplyReplacesSnapshotByPartition(t *testing.T) {
	state := NewState()
	first := events.Envelope{EventID: "evt-1", EventType: "PRICE", Source: "market", PartitionKey: "BTC", Payload: []byte(`{"price":1}`)}
	second := first
	second.EventID = "evt-2"
	second.EventType = "RISK"
	second.Payload = []byte(`{"score":2}`)
	if err := state.Apply(t.Context(), first); err != nil {
		t.Fatal(err)
	}
	if err := state.Apply(t.Context(), second); err != nil {
		t.Fatal(err)
	}
	items := state.List()
	if len(items) != 1 || items[0].EventID != "evt-2" || items[0].EventType != "RISK" {
		t.Fatalf("snapshots=%+v", items)
	}
}

func TestRiskHTTP(t *testing.T) {
	state := NewState()
	if err := state.Apply(t.Context(), events.Envelope{EventID: "evt-1", EventType: "RISK", Source: "unit", PartitionKey: "BTC", Payload: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	RegisterHTTP(mux, state)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/risk/snapshots", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "evt-1") {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
