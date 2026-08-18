package domain

import "testing"

func TestIncidentAcknowledgeIsIdempotent(t *testing.T) {
	incident := Incident{IncidentID: "inc-1", Type: "TEST", Severity: SeverityP2, Status: IncidentTriggered, Title: "test", Version: 1}
	updated, event, err := incident.Acknowledge("u-1", "IM")
	if err != nil {
		t.Fatalf("acknowledge: %v", err)
	}
	if updated.Status != IncidentAcknowledged || event.To != IncidentAcknowledged || updated.Version != 2 {
		t.Fatalf("unexpected acknowledgement: %+v %+v", updated, event)
	}
	again, event, err := updated.Acknowledge("u-1", "IM")
	if err != nil || event.Type != "" || again.Version != 2 {
		t.Fatalf("expected idempotent acknowledgement, got incident=%+v event=%+v err=%v", again, event, err)
	}
}
