package market

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/events"
)

type Connector interface {
	Name() string
	Start(context.Context, func(context.Context, PublishInput) error) error
	Stop(context.Context) error
	Health(context.Context) error
}

type Service struct {
	publisher  bus.Publisher
	connectors []Connector
}

func NewService(publisher bus.Publisher) *Service {
	if publisher == nil {
		publisher = bus.NoopPublisher{}
	}
	return &Service{publisher: publisher}
}

func NewServiceWithConnectors(publisher bus.Publisher, connectors ...Connector) *Service {
	if publisher == nil {
		publisher = bus.NoopPublisher{}
	}
	return &Service{publisher: publisher, connectors: append([]Connector(nil), connectors...)}
}

type PublishInput struct {
	EventType    string          `json:"eventType"`
	Source       string          `json:"source"`
	PartitionKey string          `json:"partitionKey"`
	Payload      json.RawMessage `json:"payload"`
}

func (s *Service) Publish(ctx context.Context, input PublishInput) (events.Envelope, error) {
	if len(input.Payload) == 0 {
		input.Payload = json.RawMessage(`{}`)
	}
	event, err := events.New(input.EventType, input.Source, input.PartitionKey, json.RawMessage(input.Payload))
	if err != nil {
		return events.Envelope{}, err
	}
	if err := s.publisher.Publish(ctx, "market.normalized", event); err != nil {
		return events.Envelope{}, fmt.Errorf("publish market event: %w", err)
	}
	return event, nil
}

func (s *Service) Close() error { return s.Stop(context.Background()) }

func (s *Service) Name() string { return "market-service" }

// Start starts injected connectors. Connector Start implementations must be
// non-blocking and own their retry/backoff loops.
func (s *Service) Start(ctx context.Context) error {
	for _, connector := range s.connectors {
		if err := connector.Start(ctx, func(ctx context.Context, input PublishInput) error {
			_, err := s.Publish(ctx, input)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Stop(ctx context.Context) error {
	var errs []error
	for index := len(s.connectors) - 1; index >= 0; index-- {
		errs = append(errs, s.connectors[index].Stop(ctx))
	}
	errs = append(errs, s.publisher.Close())
	return errors.Join(errs...)
}

func (s *Service) Health(ctx context.Context) error {
	for _, connector := range s.connectors {
		if err := connector.Health(ctx); err != nil {
			return err
		}
	}
	return nil
}
