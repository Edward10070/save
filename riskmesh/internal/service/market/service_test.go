package market

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/riskmesh/riskmesh/pkg/events"
)

type marketTestPublisher struct {
	values   []events.Envelope
	closeErr error
}

func (p *marketTestPublisher) Publish(_ context.Context, _ string, value events.Envelope) error {
	p.values = append(p.values, value)
	return nil
}

func (p *marketTestPublisher) Close() error { return p.closeErr }

func TestMarketServicePublishDefaultsAndErrors(t *testing.T) {
	publisher := &marketTestPublisher{}
	service := NewService(publisher)
	value, err := service.Publish(t.Context(), PublishInput{EventType: "TRADE", Source: "unit", PartitionKey: "BTC"})
	if err != nil || value.EventType != "TRADE" || string(value.Payload) != `{}` || len(publisher.values) != 1 {
		t.Fatalf("published value=%+v events=%+v err=%v", value, publisher.values, err)
	}
	if _, err := service.Publish(t.Context(), PublishInput{EventType: "TRADE", Source: "unit", PartitionKey: "BTC", Payload: []byte("not-json")}); err == nil {
		t.Fatal("invalid JSON payload should fail")
	}
	publisher.closeErr = errors.New("close failed")
	if err := service.Close(); !errors.Is(err, publisher.closeErr) {
		t.Fatalf("close error=%v", err)
	}
}

func TestMarketHTTP(t *testing.T) {
	publisher := &marketTestPublisher{}
	mux := http.NewServeMux()
	RegisterHTTP(mux, NewService(publisher))
	request := httptest.NewRequest(http.MethodPost, "/api/v1/market/events", strings.NewReader(`{"eventType":"TICK","source":"test","partitionKey":"BTC"}`))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted || len(publisher.values) != 1 {
		t.Fatalf("success status=%d body=%s", response.Code, response.Body.String())
	}
	request = httptest.NewRequest(http.MethodPost, "/api/v1/market/events", strings.NewReader("{"))
	response = httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "invalid_json") {
		t.Fatalf("invalid JSON status=%d body=%s", response.Code, response.Body.String())
	}
}

type marketTestConnector struct {
	started bool
	stopped bool
	sink    func(context.Context, PublishInput) error
}

func (c *marketTestConnector) Name() string { return "test-connector" }
func (c *marketTestConnector) Start(_ context.Context, sink func(context.Context, PublishInput) error) error {
	c.started = true
	c.sink = sink
	return sink(context.Background(), PublishInput{EventType: "TICK", Source: "connector", PartitionKey: "BTC"})
}
func (c *marketTestConnector) Stop(context.Context) error   { c.stopped = true; return nil }
func (c *marketTestConnector) Health(context.Context) error { return nil }

func TestMarketConnectorLifecycleAndNilPublisher(t *testing.T) {
	connector := &marketTestConnector{}
	publisher := &marketTestPublisher{}
	service := NewServiceWithConnectors(publisher, connector)
	if err := service.Start(t.Context()); err != nil || !connector.started || len(publisher.values) != 1 {
		t.Fatalf("start err=%v started=%v values=%d", err, connector.started, len(publisher.values))
	}
	if err := service.Health(t.Context()); err != nil {
		t.Fatalf("health: %v", err)
	}
	if err := service.Stop(t.Context()); err != nil || !connector.stopped {
		t.Fatalf("stop err=%v stopped=%v", err, connector.stopped)
	}
	if _, err := NewService(nil).Publish(t.Context(), PublishInput{EventType: "LOCAL", Source: "test", PartitionKey: "key"}); err != nil {
		t.Fatalf("nil publisher fallback: %v", err)
	}
}
