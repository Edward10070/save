package cache

import (
	"sync"
	"time"
)

type l1Entry[V any] struct {
	value     V
	expiresAt time.Time
}

// L1 is a bounded, TTL-based in-process cache. It intentionally stores by the
// fully qualified Redis key so invalidation messages can evict entries without
// knowing the original generic key type.
type L1[V any] struct {
	mu         sync.RWMutex
	items      map[string]l1Entry[V]
	ttl        time.Duration
	maxEntries int
}

func NewL1[V any](ttl time.Duration, maxEntries int) *L1[V] {
	if ttl <= 0 {
		ttl = 5 * time.Second
	}
	if maxEntries <= 0 {
		maxEntries = 10_000
	}
	return &L1[V]{items: make(map[string]l1Entry[V]), ttl: ttl, maxEntries: maxEntries}
}

func (c *L1[V]) Get(key string) (V, bool) {
	c.mu.RLock()
	entry, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		var zero V
		return zero, false
	}
	if time.Now().After(entry.expiresAt) {
		c.Delete(key)
		var zero V
		return zero, false
	}
	return entry.value, true
}

func (c *L1[V]) Set(key string, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.items) >= c.maxEntries {
		for existingKey := range c.items {
			delete(c.items, existingKey)
			break
		}
	}
	c.items[key] = l1Entry[V]{value: value, expiresAt: time.Now().Add(c.ttl)}
}

func (c *L1[V]) Delete(key string) {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
}

func (c *L1[V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}
