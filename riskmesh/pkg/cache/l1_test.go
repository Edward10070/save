package cache

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestL1DefaultsCapacityAndExpiration(t *testing.T) {
	cache := NewL1[string](0, 1)
	cache.Set("first", "one")
	if value, ok := cache.Get("first"); !ok || value != "one" || cache.Len() != 1 {
		t.Fatalf("first value=%q ok=%v len=%d", value, ok, cache.Len())
	}
	cache.Set("second", "two")
	if cache.Len() != 1 {
		t.Fatalf("capacity was not enforced: len=%d", cache.Len())
	}
	cache.Delete("second")
	if cache.Len() != 0 {
		t.Fatal("delete did not remove value")
	}

	expiring := NewL1[string](time.Millisecond, 10)
	expiring.Set("key", "value")
	time.Sleep(5 * time.Millisecond)
	if _, ok := expiring.Get("key"); ok {
		t.Fatal("expired value was returned")
	}
}

func TestTwoLevelWithoutBackendAndLoadError(t *testing.T) {
	cache := NewTwoLevel[string, string](nil, func(value string) string { return value }, Options[string]{Prefix: "unit:nil"})
	defer cache.Close()
	loads := 0
	value, err := cache.Read(context.Background(), "key", func(context.Context) (string, error) { loads++; return "value", nil })
	if err != nil || value != "value" || loads != 1 {
		t.Fatalf("read value=%q loads=%d err=%v", value, loads, err)
	}
	if value, err := cache.Read(context.Background(), "key", func(context.Context) (string, error) { loads++; return "other", nil }); err != nil || value != "value" || loads != 1 {
		t.Fatalf("cached read value=%q loads=%d err=%v", value, loads, err)
	}
	wantErr := errors.New("database failed")
	if _, err := cache.Read(context.Background(), "failed", func(context.Context) (string, error) { return "", wantErr }); !errors.Is(err, wantErr) {
		t.Fatalf("load error=%v", err)
	}
	if err := cache.Invalidate(context.Background(), "key"); err != nil {
		t.Fatalf("invalidate without backend: %v", err)
	}
}
