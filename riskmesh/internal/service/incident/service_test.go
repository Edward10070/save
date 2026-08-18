package incident

import (
	"context"
	"errors"
	"testing"

	"github.com/riskmesh/riskmesh/internal/domain"
	"github.com/riskmesh/riskmesh/internal/service/incident/store"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/events"
)

type incidentTestPublisher struct {
	topics []string
	values []events.Envelope
}

func (p *incidentTestPublisher) Publish(_ context.Context, topic string, value events.Envelope) error {
	p.topics = append(p.topics, topic)
	p.values = append(p.values, value)
	return nil
}

func (p *incidentTestPublisher) Close() error { return nil }

func TestServiceCreateAcknowledgeAndPublish(t *testing.T) {
	publisher := &incidentTestPublisher{}
	service := NewService(store.NewMemoryIncidentRepository(), publisher)
	created, err := service.Create(t.Context(), domain.CreateIncidentInput{Type: "VENUE_DEGRADATION", Severity: domain.SeverityP2, Title: "venue down"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Status != domain.IncidentTriggered || created.Version != 1 || len(publisher.values) != 1 || publisher.values[0].EventType != "IncidentTriggered" {
		t.Fatalf("created=%+v events=%+v", created, publisher.values)
	}
	acknowledged, err := service.Acknowledge(t.Context(), domain.AcknowledgeInput{IncidentID: created.IncidentID, UserID: "operator", Channel: "IM"})
	if err != nil || acknowledged.Status != domain.IncidentAcknowledged || acknowledged.Version != 2 {
		t.Fatalf("acknowledged=%+v err=%v", acknowledged, err)
	}
	if len(publisher.values) != 2 || publisher.values[1].EventType != "IncidentAcknowledged" {
		t.Fatalf("ack events=%+v", publisher.values)
	}
	again, err := service.Acknowledge(t.Context(), domain.AcknowledgeInput{IncidentID: created.IncidentID, UserID: "operator", Channel: "IM"})
	if err != nil || again.Version != 2 || len(publisher.values) != 2 {
		t.Fatalf("idempotent ack=%+v err=%v events=%d", again, err, len(publisher.values))
	}
	if _, err := service.Create(t.Context(), domain.CreateIncidentInput{Type: "", Severity: domain.SeverityP2, Title: "bad"}); !errors.Is(err, domain.ErrInvalidIncident) {
		t.Fatalf("invalid create=%v", err)
	}
	if err := service.Ping(t.Context()); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if err := service.Close(t.Context()); err != nil {
		t.Fatalf("close: %v", err)
	}
}

func TestServiceTriggerCarriesRiskContextAndIsIdempotent(t *testing.T) {
	publisher := &incidentTestPublisher{}
	service := NewService(store.NewMemoryIncidentRepository(), publisher)
	input := domain.TriggerIncidentInput{
		Source: "risk-service", TraceID: "trace-1",
		CorrelationID: "corr-1", Type: "BTC_HEDGE_DEGRADATION", Origin: domain.OriginSystemCorrelation, Severity: domain.SeverityP1,
		ScopeType: domain.ScopePortfolio, ScopeID: "PF-BTC-MAIN", Visibility: domain.VisibilityPrivate, RiskCategory: "MARGIN_RISK", ImpactScore: 91,
		TitleKey: "incident.btc.hedge_degradation", Summary: "BTC hedge execution is degrading", Title: "BTC Hedge Degradation",
		RelatedSignalIDs: []string{"SIG-1", "SIG-2"}, RelatedEventIDs: []string{"EVT-1"},
		CorrelationFingerprint: "tenant|account|btc|window-1",
		Impact:                 domain.Impact{NetExposureUSD: 5200000, MarginUtilization: 0.74},
	}
	created, err := service.Trigger(t.Context(), input)
	if err != nil {
		t.Fatalf("trigger: %v", err)
	}
	if created.Source != input.Source || created.TraceID != input.TraceID || created.CorrelationID != input.CorrelationID || created.IncidentClassDerived != domain.IncidentClassPortfolio || created.ImpactScore != 91 ||
		created.CorrelationFingerprint != input.CorrelationFingerprint || created.Impact.MarginUtilization != 0.74 ||
		len(created.RelatedSignalIDs) != 2 || len(publisher.values) != 1 {
		t.Fatalf("triggered incident=%+v events=%d", created, len(publisher.values))
	}

	replayed, err := service.Trigger(t.Context(), input)
	if err != nil || replayed.IncidentID != created.IncidentID || len(publisher.values) != 1 {
		t.Fatalf("expected idempotent trigger, replayed=%+v err=%v events=%d", replayed, err, len(publisher.values))
	}
	otherInput := input
	otherInput.CorrelationFingerprint = "btc|window-2"
	other, err := service.Trigger(t.Context(), otherInput)
	if err != nil || other.IncidentID == created.IncidentID || len(publisher.values) != 2 {
		t.Fatalf("different fingerprint must create a new incident, other=%+v err=%v events=%d", other, err, len(publisher.values))
	}
}

func TestServiceRejectsNotificationRuleAsIncident(t *testing.T) {
	service := NewService(store.NewMemoryIncidentRepository(), bus.NoopPublisher{})
	_, err := service.Trigger(t.Context(), domain.TriggerIncidentInput{Type: "PRICE_ALERT", Origin: domain.OriginUserNotificationRule, Severity: domain.SeverityInfo, Title: "BTC price alert"})
	if !errors.Is(err, domain.ErrIncidentNotEligible) {
		t.Fatalf("notification rule trigger error=%v", err)
	}
}

func TestServiceMergesNewSignalsIntoActiveIncident(t *testing.T) {
	publisher := &incidentTestPublisher{}
	service := NewService(store.NewMemoryIncidentRepository(), publisher)
	first, err := service.Trigger(t.Context(), domain.TriggerIncidentInput{Type: "VENUE_DEGRADATION", Severity: domain.SeverityP2, Title: "Venue degraded", CorrelationFingerprint: "venue|okx|window", RelatedSignalIDs: []string{"SIG-1"}})
	if err != nil {
		t.Fatal(err)
	}
	merged, err := service.Trigger(t.Context(), domain.TriggerIncidentInput{Type: "VENUE_DEGRADATION", Severity: domain.SeverityP2, Title: "Venue degraded", CorrelationFingerprint: "venue|okx|window", RelatedSignalIDs: []string{"SIG-2"}, ImpactScore: 72})
	if err != nil || merged.IncidentID != first.IncidentID || merged.Version != 2 || merged.ImpactScore != 72 || len(merged.RelatedSignalIDs) != 2 || len(publisher.values) != 2 {
		t.Fatalf("merge=%+v err=%v published=%d", merged, err, len(publisher.values))
	}
}

func TestServiceIncidentLifecycleTransition(t *testing.T) {
	service := NewService(store.NewMemoryIncidentRepository(), bus.NoopPublisher{})
	created, err := service.Create(t.Context(), domain.CreateIncidentInput{Type: "TEST", Severity: domain.SeverityP2, Title: "lifecycle"})
	if err != nil {
		t.Fatal(err)
	}
	acknowledged, err := service.Acknowledge(t.Context(), domain.AcknowledgeInput{IncidentID: created.IncidentID, UserID: "operator", Channel: "WEB", SessionID: "sess-1", AckToken: "ack-1"})
	if err != nil || acknowledged.Status != domain.IncidentAcknowledged {
		t.Fatalf("ack=%+v err=%v", acknowledged, err)
	}
	investigating, err := service.Transition(t.Context(), domain.TransitionInput{IncidentID: created.IncidentID, To: domain.IncidentInvestigating, ActorID: "operator", Channel: "WEB", Reason: "triage started"})
	if err != nil || investigating.Status != domain.IncidentInvestigating {
		t.Fatalf("investigating=%+v err=%v", investigating, err)
	}
	if _, err := service.Transition(t.Context(), domain.TransitionInput{IncidentID: created.IncidentID, To: domain.IncidentClosed, ActorID: "operator"}); !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("closed should require recovery path, err=%v", err)
	}
}
