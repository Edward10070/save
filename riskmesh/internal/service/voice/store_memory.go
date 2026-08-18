package voice

import (
	"context"
	"sync"
)

type MemoryRepository struct {
	mu    sync.RWMutex
	items map[string]Call
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{items: make(map[string]Call)}
}

func (r *MemoryRepository) Create(_ context.Context, value Call) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.CallID
	if _, exists := r.items[key]; exists {
		return ErrCallDuplicate
	}
	r.items[key] = value
	return nil
}

func (r *MemoryRepository) Get(_ context.Context, callID string) (Call, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.items[callID]
	if !ok {
		return Call{}, ErrCallNotFound
	}
	return value, nil
}

func (r *MemoryRepository) Update(_ context.Context, value Call) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.CallID
	if _, ok := r.items[key]; !ok {
		return ErrCallNotFound
	}
	r.items[key] = value
	return nil
}

func (r *MemoryRepository) Ping(context.Context) error  { return nil }
func (r *MemoryRepository) Close(context.Context) error { return nil }
