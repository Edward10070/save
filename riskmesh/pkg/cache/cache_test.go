package cache

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestTwoLevelReadAndCrossInstanceInvalidation(t *testing.T) {
	backend := newFakeBackend()
	first := NewTwoLevel[string, string](backend, func(key string) string { return key }, Options[string]{Prefix: "test:values", L1TTL: time.Minute, L2TTL: time.Minute, DoubleDeleteDelay: 10 * time.Millisecond})
	second := NewTwoLevel[string, string](backend, func(key string) string { return key }, Options[string]{Prefix: "test:values", L1TTL: time.Minute, L2TTL: time.Minute, DoubleDeleteDelay: 10 * time.Millisecond})
	defer first.Close()
	defer second.Close()

	loads := 0
	value, err := first.Read(context.Background(), "k1", func(context.Context) (string, error) { loads++; return "v1", nil })
	if err != nil || value != "v1" || loads != 1 {
		t.Fatalf("first read value=%q loads=%d err=%v", value, loads, err)
	}
	if value, err := first.Read(context.Background(), "k1", func(context.Context) (string, error) { loads++; return "unexpected", nil }); err != nil || value != "v1" || loads != 1 {
		t.Fatalf("l1 read value=%q loads=%d err=%v", value, loads, err)
	}
	if value, err := second.Read(context.Background(), "k1", func(context.Context) (string, error) { return "unexpected", nil }); err != nil || value != "v1" {
		t.Fatalf("l2 read value=%q err=%v", value, err)
	}

	if err := first.Invalidate(context.Background(), "k1"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for second.L1Len() != 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if second.L1Len() != 0 {
		t.Fatal("cross-instance invalidation did not evict L1")
	}
	value, err = second.Read(context.Background(), "k1", func(context.Context) (string, error) { loads++; return "v2", nil })
	if err != nil || value != "v2" {
		t.Fatalf("read after invalidation value=%q err=%v", value, err)
	}
}

func TestDoubleDeleteMutatesDatabaseBeforeDelayedInvalidation(t *testing.T) {
	backend := newFakeBackend()
	cache := NewTwoLevel[string, string](backend, func(key string) string { return key }, Options[string]{Prefix: "test:double", L1TTL: time.Minute, L2TTL: time.Minute, DoubleDeleteDelay: 10 * time.Millisecond})
	defer cache.Close()
	databaseValue := "old"
	if _, err := cache.Read(context.Background(), "k1", func(context.Context) (string, error) { return databaseValue, nil }); err != nil {
		t.Fatal(err)
	}
	if err := cache.DoubleDelete(context.Background(), "k1", func(context.Context) error { databaseValue = "new"; return nil }); err != nil {
		t.Fatal(err)
	}
	value, err := cache.Read(context.Background(), "k1", func(context.Context) (string, error) { return databaseValue, nil })
	if err != nil || value != "new" {
		t.Fatalf("value after double delete=%q err=%v", value, err)
	}
}

type fakeBackend struct {
	mu          sync.Mutex
	values      map[string]string
	subscribers map[chan string]struct{}
}

func newFakeBackend() *fakeBackend {
	return &fakeBackend{values: make(map[string]string), subscribers: make(map[chan string]struct{})}
}
func (b *fakeBackend) Get(_ context.Context, key string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	value, ok := b.values[key]
	if !ok {
		return "", ErrCacheMiss
	}
	return value, nil
}
func (b *fakeBackend) Set(_ context.Context, key, value string, _ time.Duration) error {
	b.mu.Lock()
	b.values[key] = value
	b.mu.Unlock()
	return nil
}
func (b *fakeBackend) Delete(_ context.Context, keys ...string) error {
	b.mu.Lock()
	for _, key := range keys {
		delete(b.values, key)
	}
	b.mu.Unlock()
	return nil
}
func (b *fakeBackend) Publish(_ context.Context, _ string, value string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for subscriber := range b.subscribers {
		select {
		case subscriber <- value:
		default:
		}
	}
	return nil
}
func (b *fakeBackend) Subscribe(_ context.Context, _ string) (Subscription, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	channel := make(chan string, 8)
	b.subscribers[channel] = struct{}{}
	return &fakeSubscription{backend: b, channel: channel}, nil
}

type fakeSubscription struct {
	backend *fakeBackend
	channel chan string
	once    sync.Once
}

func (s *fakeSubscription) Messages() <-chan string { return s.channel }
func (s *fakeSubscription) Close() error {
	s.once.Do(func() {
		s.backend.mu.Lock()
		delete(s.backend.subscribers, s.channel)
		close(s.channel)
		s.backend.mu.Unlock()
	})
	return nil
}
