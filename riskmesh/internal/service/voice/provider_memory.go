package voice

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

// MemoryProvider is a deterministic local provider. Production deployments
// inject a telephony/AI provider implementing Provider instead.
type MemoryProvider struct {
	mu    sync.Mutex
	items map[string]CallStatus
}

func NewMemoryProvider() *MemoryProvider {
	return &MemoryProvider{items: make(map[string]CallStatus)}
}

func (p *MemoryProvider) Name() string { return "memory" }

func (p *MemoryProvider) Start(_ context.Context, request CallRequest) (Call, error) {
	call := Call{CallID: "call_" + uuid.NewString(), UserID: request.UserID, PhoneNumber: request.PhoneNumber, CampaignID: request.CampaignID, Prompt: request.Prompt, Metadata: request.Metadata, Status: CallQueued, Provider: p.Name(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	p.mu.Lock()
	p.items[call.CallID] = call.Status
	p.mu.Unlock()
	return call, nil
}

func (p *MemoryProvider) Cancel(_ context.Context, callID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.items[callID]; !ok {
		return ErrCallNotFound
	}
	p.items[callID] = CallCanceled
	return nil
}

func (p *MemoryProvider) Health(context.Context) error { return nil }
func (p *MemoryProvider) Close() error                 { return nil }
