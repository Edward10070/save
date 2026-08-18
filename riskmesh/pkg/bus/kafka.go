package bus

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/riskmesh/riskmesh/pkg/events"
	"github.com/segmentio/kafka-go"
)

type Publisher interface {
	Publish(context.Context, string, events.Envelope) error
	Close() error
}

type KafkaPublisher struct {
	brokers []string
	logger  *slog.Logger
	mu      sync.Mutex
	writers map[string]*kafka.Writer
}

func NewKafkaPublisher(brokers []string, logger *slog.Logger) *KafkaPublisher {
	return &KafkaPublisher{brokers: brokers, logger: logger, writers: make(map[string]*kafka.Writer)}
}

func (p *KafkaPublisher) Publish(ctx context.Context, topic string, event events.Envelope) error {
	if err := event.Validate(); err != nil {
		return err
	}
	if len(p.brokers) == 0 {
		return errors.New("kafka brokers are not configured")
	}
	return p.writer(topic).WriteMessages(ctx, kafka.Message{Key: []byte(event.PartitionKey), Value: mustJSON(event)})
}

func (p *KafkaPublisher) writer(topic string) *kafka.Writer {
	p.mu.Lock()
	defer p.mu.Unlock()
	if writer, ok := p.writers[topic]; ok {
		return writer
	}
	writer := &kafka.Writer{
		Addr:         kafka.TCP(p.brokers...),
		Topic:        topic,
		Balancer:     &kafka.Hash{},
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireAll,
	}
	p.writers[topic] = writer
	return writer
}

func (p *KafkaPublisher) Close() error {
	var first error
	for _, writer := range p.writers {
		if err := writer.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

type Consumer struct {
	reader *kafka.Reader
	logger *slog.Logger
}

func NewConsumer(brokers []string, topic, groupID string, logger *slog.Logger) *Consumer {
	return newConsumer(brokers, topic, groupID, logger, kafka.FirstOffset)
}

// NewConsumerLatest is intended for ephemeral fan-out consumers such as a
// WebSocket gateway. A new gateway replica should receive events produced after
// it joins, not replay the complete durable history to currently connected
// sockets. Existing committed offsets still take precedence.
func NewConsumerLatest(brokers []string, topic, groupID string, logger *slog.Logger) *Consumer {
	return newConsumer(brokers, topic, groupID, logger, kafka.LastOffset)
}

func newConsumer(brokers []string, topic, groupID string, logger *slog.Logger, startOffset int64) *Consumer {
	return &Consumer{reader: kafka.NewReader(kafka.ReaderConfig{Brokers: brokers, GroupID: groupID, Topic: topic, MinBytes: 1, MaxBytes: 10e6, CommitInterval: time.Second, StartOffset: startOffset}), logger: logger}
}

func (c *Consumer) Run(ctx context.Context, handler func(context.Context, events.Envelope) error) error {
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		var event events.Envelope
		if err := json.Unmarshal(message.Value, &event); err != nil {
			c.logger.ErrorContext(ctx, "invalid_event", "topic", message.Topic, "partition", message.Partition, "offset", message.Offset, "error", err)
			continue
		}
		if err := handler(ctx, event); err != nil {
			c.logger.ErrorContext(ctx, "event_handler_failed", "event_id", event.EventID, "error", err)
			continue
		}
		if err := c.reader.CommitMessages(ctx, message); err != nil {
			return err
		}
	}
}

func (c *Consumer) Close() error { return c.reader.Close() }

type NoopPublisher struct{}

func (NoopPublisher) Publish(context.Context, string, events.Envelope) error { return nil }
func (NoopPublisher) Close() error                                           { return nil }

func mustJSON(value any) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		return []byte(strings.TrimSpace(err.Error()))
	}
	return data
}
