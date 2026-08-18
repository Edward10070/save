package voice

import (
	"errors"
	"testing"

	"github.com/riskmesh/riskmesh/pkg/bus"
)

func TestVoiceServiceUsesPluggableProviderAndCancellation(t *testing.T) {
	service := NewService(NewMemoryRepository(), NewMemoryProvider(), bus.NoopPublisher{})
	call, err := service.Create(t.Context(), CallRequest{UserID: "usr-a", PhoneNumber: "+10000000000", Prompt: "risk alert"})
	if err != nil || call.CallID == "" || call.Status != CallQueued || call.Provider != "memory" {
		t.Fatalf("created call=%+v err=%v", call, err)
	}
	got, err := service.Get(t.Context(), call.CallID)
	if err != nil || got.CallID != call.CallID {
		t.Fatalf("get call=%+v err=%v", got, err)
	}
	canceled, err := service.Cancel(t.Context(), call.CallID)
	if err != nil || canceled.Status != CallCanceled {
		t.Fatalf("cancel call=%+v err=%v", canceled, err)
	}
	if _, err := service.Create(t.Context(), CallRequest{}); !errors.Is(err, ErrInvalidCall) {
		t.Fatalf("invalid call=%v", err)
	}
	if err := service.Health(t.Context()); err != nil {
		t.Fatalf("health: %v", err)
	}
	if err := service.Close(t.Context()); err != nil {
		t.Fatalf("close: %v", err)
	}
}
