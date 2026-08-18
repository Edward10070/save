package store

import (
	"errors"
	"testing"
	"time"

	"github.com/riskmesh/riskmesh/internal/domain"
)

func testIncident(id string, updatedAt time.Time) domain.Incident {
	return domain.Incident{IncidentID: id, Type: "TEST", Severity: domain.SeverityP2, Status: domain.IncidentTriggered, Title: id, Version: 1, CreatedAt: updatedAt, UpdatedAt: updatedAt}
}

func TestMemoryIncidentRepositoryLifecycleAndFiltering(t *testing.T) {
	repository := NewMemoryIncidentRepository()
	now := time.Now().UTC().Truncate(time.Microsecond)
	first := testIncident("inc-1", now)
	second := testIncident("inc-2", now.Add(time.Second))
	other := testIncident("inc-3", now.Add(2*time.Second))
	for _, value := range []domain.Incident{first, second, other} {
		if err := repository.Create(t.Context(), value); err != nil {
			t.Fatalf("create %s: %v", value.IncidentID, err)
		}
	}
	if err := repository.Create(t.Context(), first); !errors.Is(err, domain.ErrInvalidIncident) {
		t.Fatalf("duplicate create=%v", err)
	}
	if got, err := repository.Get(t.Context(), "inc-1"); err != nil || got.Title != "inc-1" {
		t.Fatalf("get=%+v err=%v", got, err)
	}
	if _, err := repository.Get(t.Context(), "missing"); !errors.Is(err, domain.ErrIncidentNotFound) {
		t.Fatalf("missing get=%v", err)
	}
	items, err := repository.List(t.Context(), "")
	if err != nil || len(items) != 3 || items[0].IncidentID != "inc-3" {
		t.Fatalf("list=%+v err=%v", items, err)
	}
	items, err = repository.List(t.Context(), domain.IncidentAcknowledged)
	if err != nil || len(items) != 0 {
		t.Fatalf("filtered list=%+v err=%v", items, err)
	}

	updated := second
	updated.Status = domain.IncidentAcknowledged
	updated.Version = 2
	event := domain.IncidentEvent{IncidentID: "inc-2", Sequence: 2, Type: "ACKNOWLEDGED"}
	if err := repository.Update(t.Context(), updated, event); err != nil {
		t.Fatalf("update: %v", err)
	}
	if got, err := repository.Get(t.Context(), "inc-2"); err != nil || got.Status != domain.IncidentAcknowledged {
		t.Fatalf("updated incident=%+v err=%v", got, err)
	}
	if err := repository.Update(t.Context(), testIncident("missing", now), event); !errors.Is(err, domain.ErrIncidentNotFound) {
		t.Fatalf("missing update=%v", err)
	}
}
