package store

import (
	"context"
	"sort"
	"sync"

	"github.com/riskmesh/riskmesh/internal/domain"
)

type MemoryIncidentRepository struct {
	mu     sync.RWMutex
	items  map[string]domain.Incident
	events map[string][]domain.IncidentEvent
}

func NewMemoryIncidentRepository() *MemoryIncidentRepository {
	return &MemoryIncidentRepository{items: map[string]domain.Incident{}, events: map[string][]domain.IncidentEvent{}}
}

func (r *MemoryIncidentRepository) Create(_ context.Context, incident domain.Incident) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.items[incident.IncidentID]; exists {
		return domain.ErrInvalidIncident
	}
	r.items[incident.IncidentID] = incident
	return nil
}

func (r *MemoryIncidentRepository) Get(_ context.Context, incidentID string) (domain.Incident, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	incident, ok := r.items[incidentID]
	if !ok {
		return domain.Incident{}, domain.ErrIncidentNotFound
	}
	return incident, nil
}

func (r *MemoryIncidentRepository) List(_ context.Context, status domain.IncidentStatus) ([]domain.Incident, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]domain.Incident, 0)
	for _, incident := range r.items {
		if status == "" || incident.Status == status {
			items = append(items, incident)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (r *MemoryIncidentRepository) Update(_ context.Context, incident domain.Incident, event domain.IncidentEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[incident.IncidentID]; !ok {
		return domain.ErrIncidentNotFound
	}
	r.items[incident.IncidentID] = incident
	if event.Type != "" {
		event.EventID = event.IncidentID + "-" + itoa(event.Sequence)
		r.events[incident.IncidentID] = append(r.events[incident.IncidentID], event)
	}
	return nil
}

func (r *MemoryIncidentRepository) Ping(context.Context) error  { return nil }
func (r *MemoryIncidentRepository) Close(context.Context) error { return nil }

func itoa(value int64) string {
	if value == 0 {
		return "0"
	}
	result := ""
	for value > 0 {
		result = string(rune('0'+value%10)) + result
		value /= 10
	}
	return result
}
