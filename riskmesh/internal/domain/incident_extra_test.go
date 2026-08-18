package domain

import (
	"errors"
	"testing"
)

func TestIncidentValidationAndTransitions(t *testing.T) {
	base := Incident{IncidentID: "inc-1", Type: "TEST", Severity: SeverityP2, Status: IncidentTriggered, Title: "test", Version: 1}
	for name, value := range map[string]Incident{
		"missing id":       func() Incident { item := base; item.IncidentID = ""; return item }(),
		"missing title":    func() Incident { item := base; item.Title = ""; return item }(),
		"invalid severity": func() Incident { item := base; item.Severity = "P0"; return item }(),
		"invalid status":   func() Incident { item := base; item.Status = "UNKNOWN"; return item }(),
	} {
		t.Run(name, func(t *testing.T) {
			if !errors.Is(value.Validate(), ErrInvalidIncident) {
				t.Fatalf("validation=%v", value.Validate())
			}
		})
	}
	for _, status := range []IncidentStatus{IncidentAcknowledged, IncidentInvestigating, IncidentMitigating, IncidentMonitoring, IncidentResolved, IncidentClosed} {
		item := base
		item.Status = status
		updated, event, err := item.Acknowledge("actor", "HTTP")
		if err != nil || event.Type != "" || updated.Version != item.Version {
			t.Fatalf("status %s should be idempotent: updated=%+v event=%+v err=%v", status, updated, event, err)
		}
	}
	invalid := base
	invalid.Status = IncidentDetected
	invalid.Version = 0
	if _, _, err := invalid.Acknowledge("actor", "HTTP"); err != nil {
		t.Fatal("detected incident should acknowledge even with old version")
	}
	invalid.Status = "UNKNOWN"
	if _, _, err := invalid.Acknowledge("actor", "HTTP"); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("invalid transition=%v", err)
	}
}
