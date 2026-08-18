package incident

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/riskmesh/riskmesh/internal/domain"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

type Backend interface {
	Create(context.Context, domain.CreateIncidentInput) (domain.Incident, error)
	Get(context.Context, string) (domain.Incident, error)
	List(context.Context, domain.IncidentStatus) ([]domain.Incident, error)
	Acknowledge(context.Context, domain.AcknowledgeInput) (domain.Incident, error)
	Escalate(context.Context, domain.EscalateInput) (domain.Incident, error)
	Transition(context.Context, domain.TransitionInput) (domain.Incident, error)
}

type triggerBackend interface {
	Trigger(context.Context, domain.TriggerIncidentInput) (domain.Incident, error)
}

type HTTPHandler struct{ backend Backend }

func NewHTTPHandler(backend Backend) *HTTPHandler { return &HTTPHandler{backend: backend} }

func (h *HTTPHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/incidents", h.list)
	mux.HandleFunc("POST /api/v1/incidents/trigger", h.trigger)
	mux.HandleFunc("POST /api/v1/incidents", h.create)
	mux.HandleFunc("GET /api/v1/incidents/{incidentId}", h.get)
	mux.HandleFunc("POST /api/v1/incidents/{incidentId}/acknowledge", h.acknowledge)
	mux.HandleFunc("POST /api/v1/incidents/{incidentId}/ack", h.acknowledge)
	mux.HandleFunc("POST /api/v1/incidents/{incidentId}/escalate", h.escalate)
	mux.HandleFunc("POST /api/v1/incidents/{incidentId}/transition", h.transition)
}

type createRequest struct {
	Type        string          `json:"type"`
	Severity    domain.Severity `json:"severity"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Scope       domain.Scope    `json:"scope"`
}

type triggerRequest struct {
	Source                   string            `json:"source"`
	TraceID                  string            `json:"traceId"`
	CorrelationID            string            `json:"correlationId"`
	Type                     string            `json:"type"`
	Severity                 domain.Severity   `json:"severity"`
	ScopeType                domain.ScopeType  `json:"scopeType"`
	ScopeID                  string            `json:"scopeId"`
	Visibility               domain.Visibility `json:"visibility"`
	SubjectUserID            string            `json:"subjectUserId"`
	RiskCategory             string            `json:"riskCategory"`
	ImpactScore              float64           `json:"impactScore"`
	TitleKey                 string            `json:"titleKey"`
	Summary                  string            `json:"summary"`
	Title                    string            `json:"title"`
	Description              string            `json:"description"`
	Scope                    domain.Scope      `json:"scope"`
	Impact                   domain.Impact     `json:"impact"`
	RelatedSignalIDs         []string          `json:"relatedSignalIds"`
	RelatedEventIDs          []string          `json:"relatedEventIds"`
	CorrelationFingerprint   string            `json:"correlationFingerprint"`
	OwnerType                domain.OwnerType  `json:"ownerType"`
	OwnerID                  string            `json:"ownerId"`
	OncallScheduleID         string            `json:"oncallScheduleId"`
	ParentPlatformIncidentID string            `json:"parentPlatformIncidentId"`
	RuleRefs                 []string          `json:"ruleRefs"`
}

type acknowledgeRequest struct {
	UserID    string `json:"userId"`
	Channel   string `json:"channel"`
	Device    string `json:"device"`
	SessionID string `json:"sessionId"`
	AckToken  string `json:"ackToken"`
}

type escalateRequest struct {
	ActorID string `json:"actorId"`
	Channel string `json:"channel"`
	Reason  string `json:"reason"`
}

type transitionRequest struct {
	Status  domain.IncidentStatus `json:"status"`
	ActorID string                `json:"actorId"`
	Channel string                `json:"channel"`
	Reason  string                `json:"reason"`
}

func (h *HTTPHandler) create(w http.ResponseWriter, r *http.Request) {
	var request createRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpapi.JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	value, err := h.backend.Create(r.Context(), domain.CreateIncidentInput{Type: request.Type, Severity: request.Severity, Title: request.Title, Description: request.Description, Scope: request.Scope})
	if err != nil {
		httpapi.JSONError(w, mapError(err), "create_failed", err.Error())
		return
	}
	httpapi.JSON(w, http.StatusCreated, value)
}

func (h *HTTPHandler) trigger(w http.ResponseWriter, r *http.Request) {
	backend, ok := h.backend.(triggerBackend)
	if !ok {
		httpapi.JSONError(w, http.StatusNotImplemented, "trigger_unavailable", "incident trigger backend is unavailable")
		return
	}
	var request triggerRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpapi.JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	value, err := backend.Trigger(r.Context(), domain.TriggerIncidentInput{
		Source: request.Source, TraceID: request.TraceID, CorrelationID: request.CorrelationID,
		Type: request.Type, Origin: domain.OriginManual, Severity: request.Severity,
		ScopeType: request.ScopeType, ScopeID: request.ScopeID, Visibility: request.Visibility,
		SubjectUserID: request.SubjectUserID, RiskCategory: request.RiskCategory, ImpactScore: request.ImpactScore,
		TitleKey: request.TitleKey, Summary: request.Summary, Title: request.Title,
		Description: request.Description, Scope: request.Scope, Impact: request.Impact,
		RelatedSignalIDs: request.RelatedSignalIDs, RelatedEventIDs: request.RelatedEventIDs,
		CorrelationFingerprint: request.CorrelationFingerprint, OwnerType: request.OwnerType, OwnerID: request.OwnerID,
		OncallScheduleID: request.OncallScheduleID, ParentPlatformIncidentID: request.ParentPlatformIncidentID,
		RuleRefs: request.RuleRefs, IdempotencyKey: strings.TrimSpace(r.Header.Get("Idempotency-Key")),
	})
	if err != nil {
		httpapi.JSONError(w, mapError(err), "trigger_failed", err.Error())
		return
	}
	httpapi.JSON(w, http.StatusCreated, value)
}

func (h *HTTPHandler) list(w http.ResponseWriter, r *http.Request) {
	values, err := h.backend.List(r.Context(), domain.IncidentStatus(strings.TrimSpace(r.URL.Query().Get("status"))))
	if err != nil {
		httpapi.JSONError(w, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{"items": values})
}

func (h *HTTPHandler) get(w http.ResponseWriter, r *http.Request) {
	value, err := h.backend.Get(r.Context(), r.PathValue("incidentId"))
	if err != nil {
		httpapi.JSONError(w, mapError(err), "get_failed", err.Error())
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) acknowledge(w http.ResponseWriter, r *http.Request) {
	var request acknowledgeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpapi.JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	value, err := h.backend.Acknowledge(r.Context(), domain.AcknowledgeInput{IncidentID: r.PathValue("incidentId"), UserID: request.UserID, Channel: request.Channel, Device: request.Device, SessionID: request.SessionID, AckToken: request.AckToken})
	if err != nil {
		httpapi.JSONError(w, mapError(err), "acknowledge_failed", err.Error())
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) escalate(w http.ResponseWriter, r *http.Request) {
	var request escalateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpapi.JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	value, err := h.backend.Escalate(r.Context(), domain.EscalateInput{IncidentID: r.PathValue("incidentId"), ActorID: request.ActorID, Channel: request.Channel, Reason: request.Reason})
	if err != nil {
		httpapi.JSONError(w, mapError(err), "escalate_failed", err.Error())
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) transition(w http.ResponseWriter, r *http.Request) {
	var request transitionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpapi.JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	value, err := h.backend.Transition(r.Context(), domain.TransitionInput{IncidentID: r.PathValue("incidentId"), To: request.Status, ActorID: request.ActorID, Channel: request.Channel, Reason: request.Reason})
	if err != nil {
		httpapi.JSONError(w, mapError(err), "transition_failed", err.Error())
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func mapError(err error) int {
	switch {
	case errors.Is(err, domain.ErrIncidentNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrInvalidIncident), errors.Is(err, domain.ErrInvalidTransition), errors.Is(err, domain.ErrIncidentNotEligible):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
