package voice

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/events"
)

const callEventsTopic = "notification.jobs"

type Service struct {
	repository Repository
	provider   Provider
	publisher  bus.Publisher
}

func NewService(repository Repository, provider Provider, publisher bus.Publisher) *Service {
	if repository == nil {
		repository = NewMemoryRepository()
	}
	if provider == nil {
		provider = NewMemoryProvider()
	}
	if publisher == nil {
		publisher = bus.NoopPublisher{}
	}
	return &Service{repository: repository, provider: provider, publisher: publisher}
}

func (s *Service) Create(ctx context.Context, request CallRequest) (Call, error) {
	request.UserID = strings.TrimSpace(request.UserID)
	request.PhoneNumber = strings.TrimSpace(request.PhoneNumber)
	if err := request.Validate(); err != nil {
		return Call{}, err
	}
	call, err := s.provider.Start(ctx, request)
	if err != nil {
		return Call{}, err
	}
	if call.CallID == "" {
		call.CallID = "call_" + uuid.NewString()
	}
	if call.Status == "" {
		call.Status = CallQueued
	}
	if call.Provider == "" {
		call.Provider = s.provider.Name()
	}
	if call.CreatedAt.IsZero() {
		call.CreatedAt = time.Now().UTC()
	}
	call.UpdatedAt = call.CreatedAt
	if err := s.repository.Create(ctx, call); err != nil {
		return Call{}, err
	}
	_ = s.publish(ctx, "OutboundCallCreated", call)
	return call, nil
}

func (s *Service) Get(ctx context.Context, callID string) (Call, error) {
	return s.repository.Get(ctx, callID)
}

func (s *Service) Cancel(ctx context.Context, callID string) (Call, error) {
	call, err := s.repository.Get(ctx, callID)
	if err != nil {
		return Call{}, err
	}
	if call.Status == CallCompleted || call.Status == CallCanceled {
		return call, nil
	}
	if err := s.provider.Cancel(ctx, callID); err != nil {
		return Call{}, err
	}
	call.Status = CallCanceled
	call.UpdatedAt = time.Now().UTC()
	if err := s.repository.Update(ctx, call); err != nil {
		return Call{}, err
	}
	_ = s.publish(ctx, "OutboundCallCanceled", call)
	return call, nil
}

func (s *Service) Name() string                   { return "voice-orchestrator" }
func (s *Service) Start(context.Context) error    { return nil }
func (s *Service) Stop(ctx context.Context) error { return s.Close(ctx) }

func (s *Service) Health(ctx context.Context) error {
	if err := s.repository.Ping(ctx); err != nil {
		return err
	}
	return s.provider.Health(ctx)
}

func (s *Service) Close(ctx context.Context) error {
	providerErr := s.provider.Close()
	publisherErr := s.publisher.Close()
	repositoryErr := s.repository.Close(ctx)
	return errors.Join(providerErr, publisherErr, repositoryErr)
}

func (s *Service) publish(ctx context.Context, eventType string, call Call) error {
	event, err := events.New(eventType, s.Name(), call.CallID, call)
	if err != nil {
		return err
	}
	return s.publisher.Publish(ctx, callEventsTopic, event)
}
