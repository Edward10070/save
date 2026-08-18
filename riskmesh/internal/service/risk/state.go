package risk

import (
	"context"
	"sync"
	"time"

	"github.com/riskmesh/riskmesh/pkg/events"
)

type Snapshot struct {
	PartitionKey string    `json:"partitionKey"`
	EventType    string    `json:"eventType"`
	EventID      string    `json:"eventId"`
	Source       string    `json:"source"`
	UpdatedAt    time.Time `json:"updatedAt"`
	Payload      any       `json:"payload"`
}

type State struct {
	mu    sync.RWMutex
	items map[string]Snapshot
}

func NewState() *State { return &State{items: make(map[string]Snapshot)} }

func (s *State) Apply(_ context.Context, event events.Envelope) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[event.PartitionKey] = Snapshot{PartitionKey: event.PartitionKey, EventType: event.EventType, EventID: event.EventID, Source: event.Source, UpdatedAt: time.Now().UTC(), Payload: event.Payload}
	return nil
}

func (s *State) List() []Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Snapshot, 0, len(s.items))
	for _, item := range s.items {
		result = append(result, item)
	}
	return result
}
