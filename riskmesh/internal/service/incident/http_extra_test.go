package incident

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/riskmesh/riskmesh/internal/service/incident/store"
	"github.com/riskmesh/riskmesh/pkg/bus"
)

func TestHTTPIncidentGetAcknowledgeAndErrors(t *testing.T) {
	service := NewService(store.NewMemoryIncidentRepository(), bus.NoopPublisher{})
	mux := http.NewServeMux()
	NewHTTPHandler(service).Register(mux)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/incidents", strings.NewReader(`{"type":"TEST","severity":"P2","title":"incident"}`))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", response.Code, response.Body.String())
	}
	var created struct {
		IncidentID string `json:"incidentId"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	get := httptest.NewRecorder()
	getRequest := httptest.NewRequest(http.MethodGet, "/api/v1/incidents/"+created.IncidentID, nil)
	mux.ServeHTTP(get, getRequest)
	if get.Code != http.StatusOK || !strings.Contains(get.Body.String(), created.IncidentID) {
		t.Fatalf("get status=%d body=%s", get.Code, get.Body.String())
	}
	ack := httptest.NewRecorder()
	ackRequest := httptest.NewRequest(http.MethodPost, "/api/v1/incidents/"+created.IncidentID+"/acknowledge", strings.NewReader(`{"userId":"operator","channel":"IM"}`))
	mux.ServeHTTP(ack, ackRequest)
	if ack.Code != http.StatusOK || !strings.Contains(ack.Body.String(), "ACKNOWLEDGED") {
		t.Fatalf("ack status=%d body=%s", ack.Code, ack.Body.String())
	}
	filtered := httptest.NewRecorder()
	filteredRequest := httptest.NewRequest(http.MethodGet, "/api/v1/incidents?status=ACKNOWLEDGED", nil)
	mux.ServeHTTP(filtered, filteredRequest)
	if filtered.Code != http.StatusOK || !strings.Contains(filtered.Body.String(), created.IncidentID) {
		t.Fatalf("filtered list status=%d body=%s", filtered.Code, filtered.Body.String())
	}
	missing := httptest.NewRecorder()
	missingRequest := httptest.NewRequest(http.MethodGet, "/api/v1/incidents/missing", nil)
	mux.ServeHTTP(missing, missingRequest)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing status=%d body=%s", missing.Code, missing.Body.String())
	}
	invalid := httptest.NewRecorder()
	invalidRequest := httptest.NewRequest(http.MethodPost, "/api/v1/incidents", strings.NewReader("{"))
	mux.ServeHTTP(invalid, invalidRequest)
	if invalid.Code != http.StatusBadRequest || !strings.Contains(invalid.Body.String(), "invalid_json") {
		t.Fatalf("invalid status=%d body=%s", invalid.Code, invalid.Body.String())
	}
}

func TestHTTPIncidentTriggerFromRiskSystem(t *testing.T) {
	service := NewService(store.NewMemoryIncidentRepository(), bus.NoopPublisher{})
	mux := http.NewServeMux()
	NewHTTPHandler(service).Register(mux)
	payload := `{"source":"risk-service","traceId":"trace-1","correlationId":"corr-1","type":"BTC_HEDGE_DEGRADATION","origin":"SYSTEM_CORRELATION","severity":"P1","scopeType":"PORTFOLIO","scopeId":"PF-BTC-MAIN","visibility":"PRIVATE","riskCategory":"MARGIN_RISK","impactScore":91,"titleKey":"incident.btc.hedge_degradation","summary":"BTC hedge execution is degrading","title":"BTC Hedge Degradation","relatedSignalIds":["SIG-1","SIG-2"],"relatedEventIds":["EVT-1"],"correlationFingerprint":"btc|window-1","impact":{"netExposureUsd":5200000,"marginUtilization":0.74}}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/incidents/trigger", strings.NewReader(payload))
	request.Header.Set("Idempotency-Key", "trigger-1")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), `"relatedSignalIds":["SIG-1","SIG-2"]`) || !strings.Contains(response.Body.String(), `"incidentClassDerived":"PORTFOLIO_INCIDENT"`) || !strings.Contains(response.Body.String(), `"origin":"MANUAL"`) {
		t.Fatalf("trigger status=%d body=%s", response.Code, response.Body.String())
	}
	var first struct {
		IncidentID string `json:"incidentId"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}

	replay := httptest.NewRecorder()
	replayRequest := httptest.NewRequest(http.MethodPost, "/api/v1/incidents/trigger", strings.NewReader(payload))
	replayRequest.Header.Set("Idempotency-Key", "trigger-1")
	mux.ServeHTTP(replay, replayRequest)
	var second struct {
		IncidentID string `json:"incidentId"`
	}
	if replay.Code != http.StatusCreated || json.Unmarshal(replay.Body.Bytes(), &second) != nil || second.IncidentID != first.IncidentID {
		t.Fatalf("replay status=%d first=%s second=%s", replay.Code, first.IncidentID, replay.Body.String())
	}
}

func TestHTTPIncidentAckAliasAndEscalation(t *testing.T) {
	service := NewService(store.NewMemoryIncidentRepository(), bus.NoopPublisher{})
	mux := http.NewServeMux()
	NewHTTPHandler(service).Register(mux)
	create := httptest.NewRecorder()
	mux.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/api/v1/incidents", strings.NewReader(`{"type":"TEST","severity":"P2","title":"incident"}`)))
	var created struct {
		IncidentID string `json:"incidentId"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	ackRequest := httptest.NewRequest(http.MethodPost, "/api/v1/incidents/"+created.IncidentID+"/ack", strings.NewReader(`{"userId":"operator","channel":"WEB","device":"desktop","sessionId":"sess-1","ackToken":"ack-1"}`))
	ack := httptest.NewRecorder()
	mux.ServeHTTP(ack, ackRequest)
	if ack.Code != http.StatusOK || !strings.Contains(ack.Body.String(), `"status":"ACKNOWLEDGED"`) || !strings.Contains(ack.Body.String(), `"acknowledgedBy":"operator"`) {
		t.Fatalf("ack status=%d body=%s", ack.Code, ack.Body.String())
	}
	escalate := httptest.NewRecorder()
	escalateRequest := httptest.NewRequest(http.MethodPost, "/api/v1/incidents/"+created.IncidentID+"/escalate", strings.NewReader(`{"actorId":"operator","channel":"WEB","reason":"manual escalation"}`))
	mux.ServeHTTP(escalate, escalateRequest)
	if escalate.Code != http.StatusOK || !strings.Contains(escalate.Body.String(), `"currentEscalationStage":"IM_SENT"`) {
		t.Fatalf("escalate status=%d body=%s", escalate.Code, escalate.Body.String())
	}
}
