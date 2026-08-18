package rpc

import (
	"context"
	"errors"
	"time"

	incidentv1 "github.com/riskmesh/riskmesh/gen/incident/v1"
	"github.com/riskmesh/riskmesh/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type IncidentClient struct {
	conn   *grpc.ClientConn
	client incidentv1.IncidentServiceClient
}

func DialIncident(ctx context.Context, address string) (*IncidentClient, error) {
	dialCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(dialCtx, address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, err
	}
	return &IncidentClient{conn: conn, client: incidentv1.NewIncidentServiceClient(conn)}, nil
}

func (c *IncidentClient) Close() error { return c.conn.Close() }

func (c *IncidentClient) Create(ctx context.Context, input domain.CreateIncidentInput) (domain.Incident, error) {
	response, err := c.client.CreateIncident(ctx, &incidentv1.CreateIncidentRequest{Type: input.Type, Severity: string(input.Severity), Title: input.Title, Description: input.Description, Scope: toProtoScope(input.Scope)})
	if err != nil {
		return domain.Incident{}, err
	}
	return fromProtoIncident(response.GetIncident()), nil
}

func (c *IncidentClient) Trigger(ctx context.Context, input domain.TriggerIncidentInput) (domain.Incident, error) {
	request := &incidentv1.CreateIncidentRequest{
		Source: input.Source, TraceId: input.TraceID, CorrelationId: input.CorrelationID,
		Type: input.Type, Origin: string(input.Origin), Severity: string(input.Severity),
		ScopeType: string(input.ScopeType), ScopeId: input.ScopeID, Visibility: string(input.Visibility), SubjectUserId: input.SubjectUserID,
		RiskCategory: input.RiskCategory, ImpactScore: input.ImpactScore, TitleKey: input.TitleKey, Summary: input.Summary, Title: input.Title,
		Description: input.Description, Scope: toProtoScope(input.Scope),
		RelatedSignalIds: input.RelatedSignalIDs, RelatedEventIds: input.RelatedEventIDs,
		CorrelationFingerprint: input.CorrelationFingerprint, OwnerType: string(input.OwnerType), OwnerId: input.OwnerID, OncallScheduleId: input.OncallScheduleID,
		ParentPlatformIncidentId: input.ParentPlatformIncidentID, RuleRefs: input.RuleRefs, IdempotencyKey: input.IdempotencyKey,
	}
	request.Impact = &incidentv1.Impact{NetExposureUsd: input.Impact.NetExposureUSD, MarginUtilization: input.Impact.MarginUtilization}
	response, err := c.client.CreateIncident(ctx, request)
	if err != nil {
		return domain.Incident{}, err
	}
	return fromProtoIncident(response.GetIncident()), nil
}

func toProtoScope(value domain.Scope) *incidentv1.Scope {
	return &incidentv1.Scope{Venues: value.Venues, Instruments: value.Instruments, PortfolioIds: value.Portfolios, Services: value.Services}
}

func (c *IncidentClient) Get(ctx context.Context, incidentID string) (domain.Incident, error) {
	response, err := c.client.GetIncident(ctx, &incidentv1.GetIncidentRequest{IncidentId: incidentID})
	if err != nil {
		return domain.Incident{}, err
	}
	return fromProtoIncident(response.GetIncident()), nil
}

func (c *IncidentClient) List(ctx context.Context, incidentStatus domain.IncidentStatus) ([]domain.Incident, error) {
	response, err := c.client.ListIncidents(ctx, &incidentv1.ListIncidentsRequest{Status: string(incidentStatus)})
	if err != nil {
		return nil, err
	}
	items := make([]domain.Incident, 0, len(response.GetItems()))
	for _, item := range response.GetItems() {
		items = append(items, fromProtoIncident(item))
	}
	return items, nil
}

func (c *IncidentClient) Acknowledge(ctx context.Context, input domain.AcknowledgeInput) (domain.Incident, error) {
	response, err := c.client.AcknowledgeIncident(ctx, &incidentv1.AcknowledgeIncidentRequest{IncidentId: input.IncidentID, UserId: input.UserID, Channel: input.Channel, Device: input.Device, SessionId: input.SessionID, AckToken: input.AckToken})
	if err != nil {
		return domain.Incident{}, err
	}
	return fromProtoIncident(response.GetIncident()), nil
}

func (c *IncidentClient) Escalate(ctx context.Context, input domain.EscalateInput) (domain.Incident, error) {
	response, err := c.client.EscalateIncident(ctx, &incidentv1.EscalateIncidentRequest{IncidentId: input.IncidentID, ActorId: input.ActorID, Channel: input.Channel, Reason: input.Reason})
	if err != nil {
		return domain.Incident{}, err
	}
	return fromProtoIncident(response.GetIncident()), nil
}

func (c *IncidentClient) Transition(ctx context.Context, input domain.TransitionInput) (domain.Incident, error) {
	response, err := c.client.TransitionIncident(ctx, &incidentv1.TransitionIncidentRequest{IncidentId: input.IncidentID, Status: string(input.To), ActorId: input.ActorID, Channel: input.Channel, Reason: input.Reason})
	if err != nil {
		return domain.Incident{}, err
	}
	return fromProtoIncident(response.GetIncident()), nil
}

func fromProtoIncident(value *incidentv1.Incident) domain.Incident {
	if value == nil {
		return domain.Incident{}
	}
	incident := domain.Incident{
		IncidentID: value.GetIncidentId(), Source: value.GetSource(), TraceID: value.GetTraceId(), CorrelationID: value.GetCorrelationId(),
		Type: value.GetType(), Origin: domain.IncidentOrigin(value.GetOrigin()), IncidentClassDerived: domain.IncidentClass(value.GetIncidentClassDerived()), Severity: domain.Severity(value.GetSeverity()), Status: domain.IncidentStatus(value.GetStatus()),
		ScopeType: domain.ScopeType(value.GetScopeType()), ScopeID: value.GetScopeId(), Visibility: domain.Visibility(value.GetVisibility()), SubjectUserID: value.GetSubjectUserId(), RiskCategory: value.GetRiskCategory(), ImpactScore: value.GetImpactScore(), TitleKey: value.GetTitleKey(), Summary: value.GetSummary(),
		Title: value.GetTitle(), Description: value.GetDescription(), Version: value.GetVersion(), OwnerType: domain.OwnerType(value.GetOwnerType()), OwnerID: value.GetOwnerId(), OncallScheduleID: value.GetOncallScheduleId(), ParentPlatformIncidentID: value.GetParentPlatformIncidentId(), CurrentEscalationStage: value.GetCurrentEscalationStage(), WarRoomID: value.GetWarRoomId(), RuleRefs: value.GetRuleRefs(), IdempotencyKey: value.GetIdempotencyKey(),
		RelatedSignalIDs: value.GetRelatedSignalIds(), RelatedEventIDs: value.GetRelatedEventIds(), CorrelationFingerprint: value.GetCorrelationFingerprint(),
	}
	for _, responder := range value.GetResponders() {
		item := domain.Responder{UserID: responder.GetUserId(), Channel: responder.GetChannel(), Device: responder.GetDevice(), SessionID: responder.GetSessionId(), AckToken: responder.GetAckToken()}
		if responder.GetAckAt() != nil {
			item.AckAt = responder.GetAckAt().AsTime()
		}
		incident.Responders = append(incident.Responders, item)
	}
	if value.GetScope() != nil {
		incident.Scope = domain.Scope{Venues: value.GetScope().GetVenues(), Instruments: value.GetScope().GetInstruments(), Portfolios: value.GetScope().GetPortfolioIds(), Services: value.GetScope().GetServices()}
	}
	if value.GetImpact() != nil {
		incident.Impact = domain.Impact{NetExposureUSD: value.GetImpact().GetNetExposureUsd(), MarginUtilization: value.GetImpact().GetMarginUtilization()}
	}
	if value.GetCreatedAt() != nil {
		incident.CreatedAt = value.GetCreatedAt().AsTime()
	}
	if value.GetUpdatedAt() != nil {
		incident.UpdatedAt = value.GetUpdatedAt().AsTime()
	}
	if value.GetAcknowledgedAt() != nil {
		acknowledgedAt := value.GetAcknowledgedAt().AsTime()
		incident.AcknowledgedAt = &acknowledgedAt
	}
	incident.AcknowledgedBy = value.GetAcknowledgedBy()
	if value.GetFirstDetectedAt() != nil {
		incident.FirstDetectedAt = value.GetFirstDetectedAt().AsTime()
	}
	if value.GetTriggeredAt() != nil {
		incident.TriggeredAt = value.GetTriggeredAt().AsTime()
	}
	if value.GetResolvedAt() != nil {
		resolvedAt := value.GetResolvedAt().AsTime()
		incident.ResolvedAt = &resolvedAt
	}
	if value.GetClosedAt() != nil {
		closedAt := value.GetClosedAt().AsTime()
		incident.ClosedAt = &closedAt
	}
	return incident
}

var ErrRPCUnavailable = errors.New("rpc unavailable")
