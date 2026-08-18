package events

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Envelope is the stable transport contract between connectors and stateful
// processors. Payload remains opaque to the transport and is versioned by type.
type Envelope struct {
	EventID       string          `json:"eventId" bson:"eventId"`
	EventType     string          `json:"eventType" bson:"eventType"`
	SchemaVersion int             `json:"schemaVersion" bson:"schemaVersion"`
	Source        string          `json:"source" bson:"source"`
	PartitionKey  string          `json:"partitionKey" bson:"partitionKey"`
	EventTimeNs   int64           `json:"eventTimeNs" bson:"eventTimeNs"`
	ReceiveTimeNs int64           `json:"receiveTimeNs" bson:"receiveTimeNs"`
	Sequence      int64           `json:"sequence,omitempty" bson:"sequence,omitempty"`
	TraceID       string          `json:"traceId,omitempty" bson:"traceId,omitempty"`
	CorrelationID string          `json:"correlationId,omitempty" bson:"correlationId,omitempty"`
	Payload       json.RawMessage `json:"payload" bson:"payload"`
	RawReference  string          `json:"rawReference,omitempty" bson:"rawReference,omitempty"`
}

func New(eventType, source, partitionKey string, payload any) (Envelope, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, err
	}
	now := time.Now().UnixNano()
	return Envelope{
		EventID:       uuid.NewString(),
		EventType:     eventType,
		SchemaVersion: 1,
		Source:        source,
		PartitionKey:  partitionKey,
		EventTimeNs:   now,
		ReceiveTimeNs: now,
		TraceID:       uuid.NewString(),
		Payload:       encoded,
	}, nil
}

func (e Envelope) Validate() error {
	if e.EventID == "" || e.EventType == "" || e.Source == "" || e.PartitionKey == "" {
		return ErrInvalidEnvelope
	}
	if e.SchemaVersion < 1 || len(e.Payload) == 0 {
		return ErrInvalidEnvelope
	}
	return nil
}
