package incident

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/riskmesh/riskmesh/internal/domain"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/events"
)

const incidentEventsTopic = "incident.events"

type Service struct {
	repo      domain.IncidentRepository
	publisher bus.Publisher
	triggerMu sync.Mutex
}

func NewService(repo domain.IncidentRepository, publisher bus.Publisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

func (s *Service) Create(ctx context.Context, input domain.CreateIncidentInput) (domain.Incident, error) {
	return s.Trigger(ctx, domain.TriggerIncidentInput{
		Type: input.Type, Origin: domain.OriginManual, Severity: input.Severity, Title: input.Title,
		Description: input.Description, Scope: input.Scope,
	})
}

func (s *Service) Trigger(ctx context.Context, input domain.TriggerIncidentInput) (domain.Incident, error) {
	if input.CorrelationFingerprint != "" {
		// The repository check below is the durable source of truth. This
		// process-local guard also closes the check/create race for the local
		// Swagger and single-replica development path.
		s.triggerMu.Lock()
		defer s.triggerMu.Unlock()
	}
	if input.IdempotencyKey != "" || input.CorrelationFingerprint != "" {
		items, err := s.repo.List(ctx, "")
		if err != nil {
			return domain.Incident{}, err
		}
		for _, existing := range items {
			if !active(existing.Status) {
				continue
			}
			if input.IdempotencyKey != "" && existing.IdempotencyKey == input.IdempotencyKey {
				return existing, nil
			}
			if input.CorrelationFingerprint != "" && existing.CorrelationFingerprint == input.CorrelationFingerprint {
				updated, event, changed := existing.Merge(input)
				if !changed {
					return existing, nil
				}
				event.EventID = uuid.NewString()
				event.Sequence = updated.Version
				if err := s.repo.Update(ctx, updated, event); err != nil {
					return domain.Incident{}, err
				}
				_ = s.publish(ctx, "IncidentImpactUpdated", updated, event)
				return updated, nil
			}
		}
	}

	now := time.Now().UTC()
	origin := input.Origin
	if origin == "" {
		origin = domain.OriginSystemCorrelation
	}
	scopeType := input.ScopeType
	if scopeType == "" {
		scopeType = inferScopeType(input.Scope)
	}
	visibility := input.Visibility
	if visibility == "" {
		visibility = domain.VisibilityPlatformInternal
	}
	ownerType := input.OwnerType
	if ownerType == "" {
		ownerType = domain.OwnerSystem
	}
	title := input.Title
	if title == "" {
		title = input.Summary
	}
	if title == "" {
		title = input.TitleKey
	}
	titleKey := input.TitleKey
	if titleKey == "" {
		titleKey = input.Type
	}
	summary := input.Summary
	if summary == "" {
		summary = input.Description
	}
	incident := domain.Incident{
		IncidentID:               "inc_" + uuid.NewString(),
		Source:                   input.Source,
		TraceID:                  input.TraceID,
		CorrelationID:            input.CorrelationID,
		Type:                     input.Type,
		Origin:                   origin,
		Severity:                 input.Severity,
		Status:                   domain.IncidentTriggered,
		ScopeType:                scopeType,
		ScopeID:                  input.ScopeID,
		Visibility:               visibility,
		SubjectUserID:            input.SubjectUserID,
		RiskCategory:             input.RiskCategory,
		ImpactScore:              input.ImpactScore,
		TitleKey:                 titleKey,
		Summary:                  summary,
		Title:                    title,
		Description:              input.Description,
		Scope:                    input.Scope,
		Impact:                   input.Impact,
		RelatedSignalIDs:         append([]string(nil), input.RelatedSignalIDs...),
		RelatedEventIDs:          append([]string(nil), input.RelatedEventIDs...),
		CorrelationFingerprint:   input.CorrelationFingerprint,
		OwnerType:                ownerType,
		OwnerID:                  input.OwnerID,
		OncallScheduleID:         input.OncallScheduleID,
		ParentPlatformIncidentID: input.ParentPlatformIncidentID,
		RuleRefs:                 append([]string(nil), input.RuleRefs...),
		IdempotencyKey:           input.IdempotencyKey,
		Version:                  1,
		CreatedAt:                now,
		UpdatedAt:                now,
		FirstDetectedAt:          now,
		TriggeredAt:              now,
		CurrentEscalationStage:   "TRIGGERED",
	}
	incident.IncidentClassDerived = incident.Class()
	if err := incident.Validate(); err != nil {
		return domain.Incident{}, err
	}
	if err := s.repo.Create(ctx, incident); err != nil {
		return domain.Incident{}, err
	}
	_ = s.publish(ctx, "IncidentTriggered", incident, domain.IncidentEvent{})
	return incident, nil
}

func active(status domain.IncidentStatus) bool {
	return status != domain.IncidentResolved && status != domain.IncidentClosed && status != domain.IncidentCancelled
}

func inferScopeType(scope domain.Scope) domain.ScopeType {
	if len(scope.Portfolios) > 0 {
		return domain.ScopePortfolio
	}
	if len(scope.Instruments) > 0 {
		return domain.ScopeInstrument
	}
	if len(scope.Venues) > 0 {
		return domain.ScopeVenue
	}
	if len(scope.Services) > 0 {
		return domain.ScopeService
	}
	return domain.ScopeSystem
}

func (s *Service) Get(ctx context.Context, incidentID string) (domain.Incident, error) {
	return s.repo.Get(ctx, incidentID)
}

func (s *Service) List(ctx context.Context, status domain.IncidentStatus) ([]domain.Incident, error) {
	return s.repo.List(ctx, status)
}

func (s *Service) Acknowledge(ctx context.Context, input domain.AcknowledgeInput) (domain.Incident, error) {
	incident, err := s.repo.Get(ctx, input.IncidentID)
	if err != nil {
		return domain.Incident{}, err
	}
	updated, event, err := incident.AcknowledgeWithContext(input.UserID, input.Channel, input.Device, input.SessionID, input.AckToken)
	if err != nil {
		return domain.Incident{}, err
	}
	if event.Type == "" {
		return incident, nil
	}
	event.EventID = uuid.NewString()
	event.Sequence = updated.Version
	if err := s.repo.Update(ctx, updated, event); err != nil {
		return domain.Incident{}, err
	}
	_ = s.publish(ctx, "IncidentAcknowledged", updated, event)
	return updated, nil
}

func (s *Service) Escalate(ctx context.Context, input domain.EscalateInput) (domain.Incident, error) {
	incident, err := s.repo.Get(ctx, input.IncidentID)
	if err != nil {
		return domain.Incident{}, err
	}
	updated, event, err := incident.Escalate(input.ActorID, input.Channel, input.Reason)
	if err != nil {
		return domain.Incident{}, err
	}
	event.EventID = uuid.NewString()
	event.Sequence = updated.Version
	if err := s.repo.Update(ctx, updated, event); err != nil {
		return domain.Incident{}, err
	}
	_ = s.publish(ctx, "IncidentEscalated", updated, event)
	return updated, nil
}

func (s *Service) Transition(ctx context.Context, input domain.TransitionInput) (domain.Incident, error) {
	incident, err := s.repo.Get(ctx, input.IncidentID)
	if err != nil {
		return domain.Incident{}, err
	}
	updated, event, err := incident.Transition(input.To, input.ActorID, input.Channel, input.Reason)
	if err != nil {
		return domain.Incident{}, err
	}
	event.EventID = uuid.NewString()
	event.Sequence = updated.Version
	if err := s.repo.Update(ctx, updated, event); err != nil {
		return domain.Incident{}, err
	}
	_ = s.publish(ctx, "IncidentStatusChanged", updated, event)
	return updated, nil
}

func (s *Service) Ping(ctx context.Context) error { return s.repo.Ping(ctx) }

func (s *Service) Close(ctx context.Context) error {
	if err := s.publisher.Close(); err != nil {
		return err
	}
	return s.repo.Close(ctx)
}

func (s *Service) publish(ctx context.Context, eventType string, incident domain.Incident, timeline domain.IncidentEvent) error {
	payload := map[string]any{"incident": incident}
	if timeline.Type != "" {
		payload["timeline"] = timeline
	}
	envelope, err := eventsNew(eventType, incident.IncidentID, payload)
	if err != nil {
		return err
	}
	if incident.TraceID != "" {
		envelope.TraceID = incident.TraceID
	}
	if incident.CorrelationID != "" {
		envelope.CorrelationID = incident.CorrelationID
	}
	return s.publisher.Publish(ctx, incidentEventsTopic, envelope)
}

func eventsNew(eventType, partitionKey string, payload any) (events.Envelope, error) {
	event, err := events.New(eventType, "incident-service", partitionKey, payload)
	if err != nil {
		return events.Envelope{}, fmt.Errorf("create event: %w", err)
	}
	return event, nil
}
