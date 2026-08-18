package bus

import (
	"context"
	"strings"
	"testing"

	"github.com/riskmesh/riskmesh/pkg/events"
)

func TestKafkaPublisherValidatesAndRequiresBrokers(t *testing.T) {
	valid := events.Envelope{EventID: "evt-1", EventType: "test", Source: "unit", PartitionKey: "BTC", SchemaVersion: 1, Payload: []byte(`{}`)}
	withoutBrokers := NewKafkaPublisher(nil, nil)
	if err := withoutBrokers.Publish(context.Background(), "topic", valid); err == nil || !strings.Contains(err.Error(), "brokers") {
		t.Fatalf("missing broker error=%v", err)
	}
	invalid := valid
	invalid.EventID = ""
	if err := withoutBrokers.Publish(context.Background(), "topic", invalid); err == nil {
		t.Fatal("invalid event should be rejected before broker access")
	}
	if err := (NoopPublisher{}).Publish(context.Background(), "topic", invalid); err != nil {
		t.Fatalf("noop publisher: %v", err)
	}
	if err := (NoopPublisher{}).Close(); err != nil {
		t.Fatalf("close noop publisher: %v", err)
	}
}

func TestKafkaPublisherCachesWritersAndMustJSONHandlesMarshalErrors(t *testing.T) {
	publisher := NewKafkaPublisher([]string{"127.0.0.1:1"}, nil)
	first := publisher.writer("topic")
	second := publisher.writer("topic")
	if first != second {
		t.Fatal("writer was not cached per topic")
	}
	if err := publisher.Close(); err != nil {
		t.Fatalf("close publisher: %v", err)
	}
	if value := string(mustJSON(make(chan int))); !strings.Contains(value, "unsupported type") {
		t.Fatalf("marshal error=%q", value)
	}
}
