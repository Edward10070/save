package domain

import (
	"context"
	"errors"
	"strings"
	"time"
)

type IncidentStatus string

const (
	IncidentDetected      IncidentStatus = "DETECTED"
	IncidentTriggered     IncidentStatus = "TRIGGERED"
	IncidentAcknowledged  IncidentStatus = "ACKNOWLEDGED"
	IncidentInvestigating IncidentStatus = "INVESTIGATING"
	IncidentMitigating    IncidentStatus = "MITIGATING"
	IncidentMonitoring    IncidentStatus = "MONITORING"
	IncidentResolved      IncidentStatus = "RESOLVED"
	IncidentClosed        IncidentStatus = "CLOSED"
	IncidentSuppressed    IncidentStatus = "SUPPRESSED"
	IncidentCancelled     IncidentStatus = "CANCELLED"
)

type Severity string

const (
	SeverityInfo Severity = "INFO"
	SeverityP1   Severity = "P1"
	SeverityP2   Severity = "P2"
	SeverityP3   Severity = "P3"
)

type IncidentOrigin string

const (
	OriginSystemRule           IncidentOrigin = "SYSTEM_RULE"
	OriginTenantRule           IncidentOrigin = "TENANT_RULE"
	OriginUserNotificationRule IncidentOrigin = "USER_NOTIFICATION_RULE"
	OriginUserRiskRule         IncidentOrigin = "USER_RISK_RULE"
	OriginSystemCorrelation    IncidentOrigin = "SYSTEM_CORRELATION"
	OriginManual               IncidentOrigin = "MANUAL"
)

type ScopeType string

const (
	ScopeSystem     ScopeType = "SYSTEM"
	ScopeMarket     ScopeType = "MARKET"
	ScopeVenue      ScopeType = "VENUE"
	ScopeService    ScopeType = "SERVICE"
	ScopeInstrument ScopeType = "INSTRUMENT"
	ScopeAccount    ScopeType = "ACCOUNT"
	ScopePortfolio  ScopeType = "PORTFOLIO"
	ScopeWallet     ScopeType = "WALLET"
)

type Visibility string

const (
	VisibilityPlatformInternal Visibility = "PLATFORM_INTERNAL"
	VisibilityTenant           Visibility = "TENANT"
	VisibilityTeam             Visibility = "TEAM"
	VisibilityPrivate          Visibility = "PRIVATE"
)

type OwnerType string

const (
	OwnerUser   OwnerType = "USER"
	OwnerTeam   OwnerType = "TEAM"
	OwnerOnCall OwnerType = "ONCALL"
	OwnerSystem OwnerType = "SYSTEM"
)

type IncidentClass string

const (
	IncidentClassSystem    IncidentClass = "SYSTEM_INCIDENT"
	IncidentClassTenant    IncidentClass = "TENANT_INCIDENT"
	IncidentClassPortfolio IncidentClass = "PORTFOLIO_INCIDENT"
)

type Scope struct {
	Venues      []string `json:"venues,omitempty" bson:"venues,omitempty"`
	Instruments []string `json:"instruments,omitempty" bson:"instruments,omitempty"`
	Portfolios  []string `json:"portfolioIds,omitempty" bson:"portfolioIds,omitempty"`
	Services    []string `json:"services,omitempty" bson:"services,omitempty"`
}

type Impact struct {
	NetExposureUSD    float64 `json:"netExposureUsd,omitempty" bson:"netExposureUsd,omitempty"`
	MarginUtilization float64 `json:"marginUtilization,omitempty" bson:"marginUtilization,omitempty"`
}

type Incident struct {
	IncidentID               string         `json:"incidentId" bson:"incidentId"`
	Source                   string         `json:"source,omitempty" bson:"source,omitempty"`
	TraceID                  string         `json:"traceId,omitempty" bson:"traceId,omitempty"`
	CorrelationID            string         `json:"correlationId,omitempty" bson:"correlationId,omitempty"`
	Type                     string         `json:"type" bson:"type"`
	Origin                   IncidentOrigin `json:"origin" bson:"origin"`
	IncidentClassDerived     IncidentClass  `json:"incidentClassDerived,omitempty" bson:"incidentClassDerived,omitempty"`
	Severity                 Severity       `json:"severity" bson:"severity"`
	Status                   IncidentStatus `json:"status" bson:"status"`
	ScopeType                ScopeType      `json:"scopeType" bson:"scopeType"`
	ScopeID                  string         `json:"scopeId,omitempty" bson:"scopeId,omitempty"`
	Visibility               Visibility     `json:"visibility" bson:"visibility"`
	SubjectUserID            string         `json:"subjectUserId,omitempty" bson:"subjectUserId,omitempty"`
	RiskCategory             string         `json:"riskCategory,omitempty" bson:"riskCategory,omitempty"`
	ImpactScore              float64        `json:"impactScore,omitempty" bson:"impactScore,omitempty"`
	TitleKey                 string         `json:"titleKey,omitempty" bson:"titleKey,omitempty"`
	Summary                  string         `json:"summary,omitempty" bson:"summary,omitempty"`
	Title                    string         `json:"title" bson:"title"`
	Description              string         `json:"description,omitempty" bson:"description,omitempty"`
	Scope                    Scope          `json:"scope,omitempty" bson:"scope,omitempty"`
	Impact                   Impact         `json:"impact,omitempty" bson:"impact,omitempty"`
	RelatedSignalIDs         []string       `json:"relatedSignalIds,omitempty" bson:"relatedSignalIds,omitempty"`
	RelatedEventIDs          []string       `json:"relatedEventIds,omitempty" bson:"relatedEventIds,omitempty"`
	CorrelationFingerprint   string         `json:"correlationFingerprint,omitempty" bson:"correlationFingerprint,omitempty"`
	Owner                    *Owner         `json:"owner,omitempty" bson:"owner,omitempty"`
	OwnerType                OwnerType      `json:"ownerType" bson:"ownerType"`
	OwnerID                  string         `json:"ownerId,omitempty" bson:"ownerId,omitempty"`
	OncallScheduleID         string         `json:"oncallScheduleId,omitempty" bson:"oncallScheduleId,omitempty"`
	ParentPlatformIncidentID string         `json:"parentPlatformIncidentId,omitempty" bson:"parentPlatformIncidentId,omitempty"`
	AcknowledgedAt           *time.Time     `json:"acknowledgedAt,omitempty" bson:"acknowledgedAt,omitempty"`
	AcknowledgedBy           string         `json:"acknowledgedBy,omitempty" bson:"acknowledgedBy,omitempty"`
	FirstDetectedAt          time.Time      `json:"firstDetectedAt" bson:"firstDetectedAt"`
	TriggeredAt              time.Time      `json:"triggeredAt" bson:"triggeredAt"`
	ResolvedAt               *time.Time     `json:"resolvedAt,omitempty" bson:"resolvedAt,omitempty"`
	ClosedAt                 *time.Time     `json:"closedAt,omitempty" bson:"closedAt,omitempty"`
	CurrentEscalationStage   string         `json:"currentEscalationStage,omitempty" bson:"currentEscalationStage,omitempty"`
	WarRoomID                string         `json:"warRoomId,omitempty" bson:"warRoomId,omitempty"`
	RuleRefs                 []string       `json:"ruleRefs,omitempty" bson:"ruleRefs,omitempty"`
	IdempotencyKey           string         `json:"idempotencyKey,omitempty" bson:"idempotencyKey,omitempty"`
	Responders               []Responder    `json:"responders,omitempty" bson:"responders,omitempty"`
	Version                  int64          `json:"version" bson:"version"`
	CreatedAt                time.Time      `json:"createdAt" bson:"createdAt"`
	UpdatedAt                time.Time      `json:"updatedAt" bson:"updatedAt"`
}

type Responder struct {
	UserID    string    `json:"userId" bson:"userId"`
	Channel   string    `json:"channel,omitempty" bson:"channel,omitempty"`
	Device    string    `json:"device,omitempty" bson:"device,omitempty"`
	SessionID string    `json:"sessionId,omitempty" bson:"sessionId,omitempty"`
	AckToken  string    `json:"ackToken,omitempty" bson:"ackToken,omitempty"`
	AckAt     time.Time `json:"ackAt" bson:"ackAt"`
}

type Owner struct {
	TeamID string `json:"teamId,omitempty" bson:"teamId,omitempty"`
	UserID string `json:"userId,omitempty" bson:"userId,omitempty"`
}

type IncidentEvent struct {
	EventID    string         `json:"eventId" bson:"eventId"`
	IncidentID string         `json:"incidentId" bson:"incidentId"`
	Sequence   int64          `json:"sequence" bson:"sequence"`
	Type       string         `json:"type" bson:"type"`
	From       IncidentStatus `json:"from,omitempty" bson:"from,omitempty"`
	To         IncidentStatus `json:"to,omitempty" bson:"to,omitempty"`
	ActorID    string         `json:"actorId,omitempty" bson:"actorId,omitempty"`
	Channel    string         `json:"channel,omitempty" bson:"channel,omitempty"`
	Device     string         `json:"device,omitempty" bson:"device,omitempty"`
	SessionID  string         `json:"sessionId,omitempty" bson:"sessionId,omitempty"`
	Reason     string         `json:"reason,omitempty" bson:"reason,omitempty"`
	FromStage  string         `json:"fromStage,omitempty" bson:"fromStage,omitempty"`
	ToStage    string         `json:"toStage,omitempty" bson:"toStage,omitempty"`
	CreatedAt  time.Time      `json:"createdAt" bson:"createdAt"`
}

type CreateIncidentInput struct {
	Type        string
	Severity    Severity
	Title       string
	Description string
	Scope       Scope
}

// TriggerIncidentInput is the result emitted by the risk/correlation system.
// The trigger endpoint exists only as a temporary integration boundary until
// the risk system can call the service directly.
type TriggerIncidentInput struct {
	Source                   string
	TraceID                  string
	CorrelationID            string
	Type                     string
	Origin                   IncidentOrigin
	Severity                 Severity
	ScopeType                ScopeType
	ScopeID                  string
	Visibility               Visibility
	SubjectUserID            string
	RiskCategory             string
	ImpactScore              float64
	TitleKey                 string
	Summary                  string
	Title                    string
	Description              string
	Scope                    Scope
	Impact                   Impact
	RelatedSignalIDs         []string
	RelatedEventIDs          []string
	CorrelationFingerprint   string
	OwnerType                OwnerType
	OwnerID                  string
	OncallScheduleID         string
	ParentPlatformIncidentID string
	RuleRefs                 []string
	IdempotencyKey           string
}

type AcknowledgeInput struct {
	IncidentID string
	UserID     string
	Channel    string
	Device     string
	SessionID  string
	AckToken   string
}

type EscalateInput struct {
	IncidentID string
	ActorID    string
	Channel    string
	Reason     string
}

type TransitionInput struct {
	IncidentID string
	To         IncidentStatus
	ActorID    string
	Channel    string
	Reason     string
}

type IncidentRepository interface {
	Create(context.Context, Incident) error
	Get(context.Context, string) (Incident, error)
	List(context.Context, IncidentStatus) ([]Incident, error)
	Update(context.Context, Incident, IncidentEvent) error
	Ping(context.Context) error
	Close(context.Context) error
}

var (
	ErrIncidentNotFound    = errors.New("incident not found")
	ErrInvalidIncident     = errors.New("invalid incident")
	ErrInvalidTransition   = errors.New("invalid incident status transition")
	ErrIncidentNotEligible = errors.New("incident is not eligible for incident creation")
)

func (i Incident) Validate() error {
	if i.IncidentID == "" || i.Type == "" || i.Title == "" {
		return ErrInvalidIncident
	}
	if !validSeverity(i.Severity) || !validStatus(i.Status) {
		return ErrInvalidIncident
	}
	if i.Origin == OriginUserNotificationRule {
		return ErrIncidentNotEligible
	}
	if (i.ScopeType != "" && !validScopeType(i.ScopeType)) || (i.Visibility != "" && !validVisibility(i.Visibility)) || (i.OwnerType != "" && !validOwnerType(i.OwnerType)) {
		return ErrInvalidIncident
	}
	return nil
}

func (i Incident) Class() IncidentClass {
	if i.ScopeType == ScopeAccount || i.ScopeType == ScopePortfolio || i.ScopeType == ScopeWallet {
		return IncidentClassPortfolio
	}
	if i.Visibility == VisibilityTenant || i.Visibility == VisibilityTeam {
		return IncidentClassTenant
	}
	return IncidentClassSystem
}

func (i Incident) Acknowledge(actorID, channel string) (Incident, IncidentEvent, error) {
	return i.AcknowledgeWithContext(actorID, channel, "", "", "")
}

func (i Incident) AcknowledgeWithContext(actorID, channel, device, sessionID, ackToken string) (Incident, IncidentEvent, error) {
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return i, IncidentEvent{}, ErrInvalidIncident
	}
	for _, responder := range i.Responders {
		if responder.UserID == actorID && (ackToken == "" || responder.AckToken == ackToken) {
			return i, IncidentEvent{}, nil
		}
	}
	if len(i.Responders) == 0 && (i.Status == IncidentAcknowledged || i.Status == IncidentInvestigating || i.Status == IncidentMitigating || i.Status == IncidentMonitoring || i.Status == IncidentResolved || i.Status == IncidentClosed) {
		return i, IncidentEvent{}, nil
	}
	if i.Status == IncidentAcknowledged || i.Status == IncidentInvestigating || i.Status == IncidentMitigating || i.Status == IncidentMonitoring || i.Status == IncidentResolved || i.Status == IncidentClosed {
		now := time.Now().UTC()
		i.Responders = append(i.Responders, Responder{UserID: actorID, Channel: channel, Device: device, SessionID: sessionID, AckToken: ackToken, AckAt: now})
		i.Version++
		i.UpdatedAt = now
		return i, IncidentEvent{IncidentID: i.IncidentID, Type: "RESPONDER_ACKNOWLEDGED", ActorID: actorID, Channel: channel, Device: device, SessionID: sessionID, CreatedAt: now}, nil
	}
	if i.Status != IncidentDetected && i.Status != IncidentTriggered {
		return i, IncidentEvent{}, ErrInvalidTransition
	}
	now := time.Now().UTC()
	from := i.Status
	i.Status = IncidentAcknowledged
	i.AcknowledgedAt = &now
	i.AcknowledgedBy = actorID
	i.Responders = append(i.Responders, Responder{UserID: actorID, Channel: channel, Device: device, SessionID: sessionID, AckToken: ackToken, AckAt: now})
	i.Version++
	i.UpdatedAt = now
	return i, IncidentEvent{IncidentID: i.IncidentID, Type: "ACKNOWLEDGED", From: from, To: i.Status, ActorID: actorID, Channel: channel, Device: device, SessionID: sessionID, CreatedAt: now}, nil
}

func (i Incident) Escalate(actorID, channel, reason string) (Incident, IncidentEvent, error) {
	if i.Status == IncidentResolved || i.Status == IncidentClosed || i.Status == IncidentCancelled {
		return i, IncidentEvent{}, ErrInvalidTransition
	}
	now := time.Now().UTC()
	from := i.CurrentEscalationStage
	if from == "" {
		from = "TRIGGERED"
	}
	i.CurrentEscalationStage = nextEscalationStage(from)
	i.Version++
	i.UpdatedAt = now
	return i, IncidentEvent{IncidentID: i.IncidentID, Type: "ESCALATED", ActorID: actorID, Channel: channel, FromStage: from, ToStage: i.CurrentEscalationStage, Reason: reason, CreatedAt: now}, nil
}

func (i Incident) Transition(to IncidentStatus, actorID, channel, reason string) (Incident, IncidentEvent, error) {
	if !validStatus(to) || !canTransition(i.Status, to) {
		return i, IncidentEvent{}, ErrInvalidTransition
	}
	now := time.Now().UTC()
	from := i.Status
	i.Status = to
	if to == IncidentResolved {
		i.ResolvedAt = &now
	}
	if to == IncidentClosed {
		i.ClosedAt = &now
	}
	i.Version++
	i.UpdatedAt = now
	return i, IncidentEvent{IncidentID: i.IncidentID, Type: "STATUS_CHANGED", From: from, To: to, ActorID: actorID, Channel: channel, Reason: reason, CreatedAt: now}, nil
}

func (i Incident) Merge(input TriggerIncidentInput) (Incident, IncidentEvent, bool) {
	changed := false
	for _, id := range input.RelatedSignalIDs {
		if appendUnique(&i.RelatedSignalIDs, id) {
			changed = true
		}
	}
	for _, id := range input.RelatedEventIDs {
		if appendUnique(&i.RelatedEventIDs, id) {
			changed = true
		}
	}
	if input.ImpactScore > i.ImpactScore {
		i.ImpactScore = input.ImpactScore
		changed = true
	}
	if input.Impact.NetExposureUSD != 0 && input.Impact.NetExposureUSD != i.Impact.NetExposureUSD {
		i.Impact.NetExposureUSD = input.Impact.NetExposureUSD
		changed = true
	}
	if input.Impact.MarginUtilization != 0 && input.Impact.MarginUtilization != i.Impact.MarginUtilization {
		i.Impact.MarginUtilization = input.Impact.MarginUtilization
		changed = true
	}
	if !changed {
		return i, IncidentEvent{}, false
	}
	now := time.Now().UTC()
	i.Version++
	i.UpdatedAt = now
	return i, IncidentEvent{IncidentID: i.IncidentID, Type: "IMPACT_UPDATED", CreatedAt: now}, true
}

func validSeverity(value Severity) bool {
	return value == SeverityInfo || value == SeverityP1 || value == SeverityP2 || value == SeverityP3
}

func validStatus(value IncidentStatus) bool {
	return value == IncidentDetected || value == IncidentTriggered || value == IncidentAcknowledged || value == IncidentInvestigating || value == IncidentMitigating || value == IncidentMonitoring || value == IncidentResolved || value == IncidentClosed || value == IncidentSuppressed || value == IncidentCancelled
}

func validScopeType(value ScopeType) bool {
	return value == ScopeSystem || value == ScopeMarket || value == ScopeVenue || value == ScopeService || value == ScopeInstrument || value == ScopeAccount || value == ScopePortfolio || value == ScopeWallet
}

func validVisibility(value Visibility) bool {
	return value == VisibilityPlatformInternal || value == VisibilityTenant || value == VisibilityTeam || value == VisibilityPrivate
}

func validOwnerType(value OwnerType) bool {
	return value == OwnerUser || value == OwnerTeam || value == OwnerOnCall || value == OwnerSystem
}

func appendUnique(values *[]string, value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	for _, existing := range *values {
		if existing == value {
			return false
		}
	}
	*values = append(*values, value)
	return true
}

func nextEscalationStage(stage string) string {
	switch stage {
	case "TRIGGERED":
		return "IM_SENT"
	case "IM_SENT":
		return "PUSH_SENT"
	case "PUSH_SENT":
		return "WAIT_ACK"
	case "WAIT_ACK":
		return "SMS_SENT"
	case "SMS_SENT":
		return "AI_CALLING"
	default:
		return "ESCALATE_SECONDARY"
	}
}

func canTransition(from, to IncidentStatus) bool {
	if from == to {
		return false
	}
	if to == IncidentSuppressed || to == IncidentCancelled {
		return from != IncidentClosed && from != IncidentResolved && from != IncidentCancelled
	}
	switch from {
	case IncidentDetected:
		return to == IncidentTriggered
	case IncidentTriggered:
		return to == IncidentAcknowledged
	case IncidentAcknowledged:
		return to == IncidentInvestigating
	case IncidentInvestigating:
		return to == IncidentMitigating || to == IncidentMonitoring
	case IncidentMitigating:
		return to == IncidentMonitoring || to == IncidentResolved
	case IncidentMonitoring:
		return to == IncidentResolved
	case IncidentResolved:
		return to == IncidentClosed
	default:
		return false
	}
}
