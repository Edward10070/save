package rpc

import (
	"context"
	"errors"
	"time"

	incidentv1 "github.com/riskmesh/riskmesh/gen/incident/v1"
	"github.com/riskmesh/riskmesh/internal/domain"
	"github.com/riskmesh/riskmesh/internal/service/incident"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type IncidentServer struct {
	incidentv1.UnimplementedIncidentServiceServer
	service *incident.Service
}

func NewIncidentServer(service *incident.Service) *IncidentServer {
	return &IncidentServer{service: service}
}

func (s *IncidentServer) CreateIncident(ctx context.Context, request *incidentv1.CreateIncidentRequest) (*incidentv1.CreateIncidentResponse, error) {
	value, err := s.service.Trigger(ctx, fromProtoTriggerInput(request))
	if err != nil {
		return nil, toStatus(err)
	}
	return &incidentv1.CreateIncidentResponse{Incident: toProtoIncident(value)}, nil
}

func (s *IncidentServer) GetIncident(ctx context.Context, request *incidentv1.GetIncidentRequest) (*incidentv1.GetIncidentResponse, error) {
	value, err := s.service.Get(ctx, request.GetIncidentId())
	if err != nil {
		return nil, toStatus(err)
	}
	return &incidentv1.GetIncidentResponse{Incident: toProtoIncident(value)}, nil
}

func (s *IncidentServer) ListIncidents(ctx context.Context, request *incidentv1.ListIncidentsRequest) (*incidentv1.ListIncidentsResponse, error) {
	values, err := s.service.List(ctx, domain.IncidentStatus(request.GetStatus()))
	if err != nil {
		return nil, toStatus(err)
	}
	items := make([]*incidentv1.Incident, 0, len(values))
	for _, value := range values {
		items = append(items, toProtoIncident(value))
	}
	return &incidentv1.ListIncidentsResponse{Items: items}, nil
}

func (s *IncidentServer) AcknowledgeIncident(ctx context.Context, request *incidentv1.AcknowledgeIncidentRequest) (*incidentv1.AcknowledgeIncidentResponse, error) {
	value, err := s.service.Acknowledge(ctx, domain.AcknowledgeInput{IncidentID: request.GetIncidentId(), UserID: request.GetUserId(), Channel: request.GetChannel(), Device: request.GetDevice(), SessionID: request.GetSessionId(), AckToken: request.GetAckToken()})
	if err != nil {
		return nil, toStatus(err)
	}
	return &incidentv1.AcknowledgeIncidentResponse{Incident: toProtoIncident(value)}, nil
}

func (s *IncidentServer) EscalateIncident(ctx context.Context, request *incidentv1.EscalateIncidentRequest) (*incidentv1.EscalateIncidentResponse, error) {
	value, err := s.service.Escalate(ctx, domain.EscalateInput{IncidentID: request.GetIncidentId(), ActorID: request.GetActorId(), Channel: request.GetChannel(), Reason: request.GetReason()})
	if err != nil {
		return nil, toStatus(err)
	}
	return &incidentv1.EscalateIncidentResponse{Incident: toProtoIncident(value)}, nil
}

func (s *IncidentServer) TransitionIncident(ctx context.Context, request *incidentv1.TransitionIncidentRequest) (*incidentv1.TransitionIncidentResponse, error) {
	value, err := s.service.Transition(ctx, domain.TransitionInput{IncidentID: request.GetIncidentId(), To: domain.IncidentStatus(request.GetStatus()), ActorID: request.GetActorId(), Channel: request.GetChannel(), Reason: request.GetReason()})
	if err != nil {
		return nil, toStatus(err)
	}
	return &incidentv1.TransitionIncidentResponse{Incident: toProtoIncident(value)}, nil
}

func fromProtoScope(value *incidentv1.Scope) domain.Scope {
	if value == nil {
		return domain.Scope{}
	}
	return domain.Scope{Venues: value.GetVenues(), Instruments: value.GetInstruments(), Portfolios: value.GetPortfolioIds(), Services: value.GetServices()}
}

func fromProtoTriggerInput(request *incidentv1.CreateIncidentRequest) domain.TriggerIncidentInput {
	input := domain.TriggerIncidentInput{
		Source: request.GetSource(), TraceID: request.GetTraceId(), CorrelationID: request.GetCorrelationId(),
		Type: request.GetType(), Origin: domain.IncidentOrigin(request.GetOrigin()), Severity: domain.Severity(request.GetSeverity()),
		ScopeType: domain.ScopeType(request.GetScopeType()), ScopeID: request.GetScopeId(), Visibility: domain.Visibility(request.GetVisibility()),
		SubjectUserID: request.GetSubjectUserId(), RiskCategory: request.GetRiskCategory(), ImpactScore: request.GetImpactScore(),
		TitleKey: request.GetTitleKey(), Summary: request.GetSummary(), Title: request.GetTitle(),
		Description: request.GetDescription(), Scope: fromProtoScope(request.GetScope()),
		RelatedSignalIDs: request.GetRelatedSignalIds(), RelatedEventIDs: request.GetRelatedEventIds(),
		CorrelationFingerprint: request.GetCorrelationFingerprint(), OwnerType: domain.OwnerType(request.GetOwnerType()), OwnerID: request.GetOwnerId(),
		OncallScheduleID: request.GetOncallScheduleId(), ParentPlatformIncidentID: request.GetParentPlatformIncidentId(),
		RuleRefs: request.GetRuleRefs(), IdempotencyKey: request.GetIdempotencyKey(),
	}
	if value := request.GetImpact(); value != nil {
		input.Impact = domain.Impact{NetExposureUSD: value.GetNetExposureUsd(), MarginUtilization: value.GetMarginUtilization()}
	}
	return input
}

func toProtoIncident(value domain.Incident) *incidentv1.Incident {
	return &incidentv1.Incident{
		IncidentId: value.IncidentID, Source: value.Source, TraceId: value.TraceID, CorrelationId: value.CorrelationID,
		Type: value.Type, Origin: string(value.Origin), IncidentClassDerived: string(value.IncidentClassDerived), Severity: string(value.Severity), Status: string(value.Status),
		ScopeType: string(value.ScopeType), ScopeId: value.ScopeID, Visibility: string(value.Visibility), SubjectUserId: value.SubjectUserID,
		RiskCategory: value.RiskCategory, ImpactScore: value.ImpactScore, TitleKey: value.TitleKey, Summary: value.Summary, Title: value.Title,
		Description: value.Description, Version: value.Version,
		OwnerType: string(value.OwnerType), OwnerId: value.OwnerID, OncallScheduleId: value.OncallScheduleID, ParentPlatformIncidentId: value.ParentPlatformIncidentID,
		AcknowledgedAt: timestampOrNil(value.AcknowledgedAt), AcknowledgedBy: value.AcknowledgedBy, FirstDetectedAt: timestampOrNilValue(value.FirstDetectedAt), TriggeredAt: timestampOrNilValue(value.TriggeredAt),
		ResolvedAt: timestampOrNil(value.ResolvedAt), ClosedAt: timestampOrNil(value.ClosedAt), CurrentEscalationStage: value.CurrentEscalationStage, WarRoomId: value.WarRoomID, RuleRefs: value.RuleRefs, IdempotencyKey: value.IdempotencyKey,
		Responders:       toProtoResponders(value.Responders),
		Scope:            &incidentv1.Scope{Venues: value.Scope.Venues, Instruments: value.Scope.Instruments, PortfolioIds: value.Scope.Portfolios, Services: value.Scope.Services},
		Impact:           &incidentv1.Impact{NetExposureUsd: value.Impact.NetExposureUSD, MarginUtilization: value.Impact.MarginUtilization},
		RelatedSignalIds: value.RelatedSignalIDs, RelatedEventIds: value.RelatedEventIDs, CorrelationFingerprint: value.CorrelationFingerprint,
		CreatedAt: timestamppb.New(value.CreatedAt), UpdatedAt: timestamppb.New(value.UpdatedAt),
	}
}

func toProtoResponders(values []domain.Responder) []*incidentv1.Responder {
	items := make([]*incidentv1.Responder, 0, len(values))
	for _, value := range values {
		items = append(items, &incidentv1.Responder{UserId: value.UserID, Channel: value.Channel, Device: value.Device, SessionId: value.SessionID, AckToken: value.AckToken, AckAt: timestamppb.New(value.AckAt)})
	}
	return items
}

func timestampOrNil(value *time.Time) *timestamppb.Timestamp {
	if value == nil {
		return nil
	}
	return timestamppb.New(*value)
}

func timestampOrNilValue(value time.Time) *timestamppb.Timestamp {
	if value.IsZero() {
		return nil
	}
	return timestamppb.New(value)
}

func toStatus(err error) error {
	switch {
	case errors.Is(err, domain.ErrIncidentNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrInvalidIncident), errors.Is(err, domain.ErrInvalidTransition):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
