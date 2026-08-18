package events

import (
	"errors"
	"testing"
)

func TestNewEnvelopeAndValidate(t *testing.T) {
	value, err := New("market.normalized", "market-service", "BTC", map[string]any{"price": 42})
	if err != nil {
		t.Fatalf("new envelope: %v", err)
	}
	if err := value.Validate(); err != nil {
		t.Fatalf("validate envelope: %v", err)
	}
	if value.EventID == "" || value.TraceID == "" || value.SchemaVersion != 1 || value.EventTimeNs == 0 || value.ReceiveTimeNs == 0 {
		t.Fatalf("envelope metadata is incomplete: %+v", value)
	}

	if _, err := New("invalid", "source", "partition", func() {}); err == nil {
		t.Fatal("expected marshal error for unsupported payload")
	}
}

func TestEnvelopeValidateRejectsMissingRequiredFields(t *testing.T) {
	base := Envelope{EventID: "evt-1", EventType: "type", Source: "source", PartitionKey: "partition", SchemaVersion: 1, Payload: []byte(`{}`)}
	cases := map[string]Envelope{
		"missing event id":   func() Envelope { value := base; value.EventID = ""; return value }(),
		"missing event type": func() Envelope { value := base; value.EventType = ""; return value }(),
		"missing source":     func() Envelope { value := base; value.Source = ""; return value }(),
		"missing partition":  func() Envelope { value := base; value.PartitionKey = ""; return value }(),
		"invalid schema":     func() Envelope { value := base; value.SchemaVersion = 0; return value }(),
		"missing payload":    func() Envelope { value := base; value.Payload = nil; return value }(),
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			if !errors.Is(value.Validate(), ErrInvalidEnvelope) {
				t.Fatalf("validate=%v, want %v", value.Validate(), ErrInvalidEnvelope)
			}
		})
	}
}
