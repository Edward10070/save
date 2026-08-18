package cache

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

type Options[V any] struct {
	Prefix            string
	L1TTL             time.Duration
	L2TTL             time.Duration
	L1MaxEntries      int
	DoubleDeleteDelay time.Duration
	Logger            *slog.Logger
	Marshal           func(V) ([]byte, error)
	Unmarshal         func([]byte, *V) error
}

type TwoLevel[K comparable, V any] struct {
	backend           Backend
	prefix            string
	l2TTL             time.Duration
	doubleDeleteDelay time.Duration
	key               func(K) string
	marshal           func(V) ([]byte, error)
	unmarshal         func([]byte, *V) error
	l1                *L1[V]
	logger            *slog.Logger
	flight            singleflight.Group
	subscription      Subscription
	stop              chan struct{}
	closed            chan struct{}
	closeOnce         sync.Once
}

func NewTwoLevel[K comparable, V any](backend Backend, key func(K) string, options Options[V]) *TwoLevel[K, V] {
	if options.Prefix == "" {
		options.Prefix = "riskmesh:cache"
	}
	if options.L2TTL <= 0 {
		options.L2TTL = 30 * time.Second
	}
	if options.DoubleDeleteDelay <= 0 {
		options.DoubleDeleteDelay = 200 * time.Millisecond
	}
	if options.Logger == nil {
		options.Logger = slog.Default()
	}
	if options.Marshal == nil {
		options.Marshal = func(value V) ([]byte, error) { return json.Marshal(value) }
	}
	if options.Unmarshal == nil {
		options.Unmarshal = func(data []byte, value *V) error { return json.Unmarshal(data, value) }
	}
	c := &TwoLevel[K, V]{backend: backend, prefix: options.Prefix, l2TTL: options.L2TTL, doubleDeleteDelay: options.DoubleDeleteDelay, key: key, marshal: options.Marshal, unmarshal: options.Unmarshal, l1: NewL1[V](options.L1TTL, options.L1MaxEntries), logger: options.Logger, stop: make(chan struct{}), closed: make(chan struct{})}
	if backend == nil {
		close(c.closed)
		return c
	}
	subscription, err := backend.Subscribe(context.Background(), c.channel())
	if err != nil {
		c.logger.Warn("cache_invalidation_subscribe_failed", "channel", c.channel(), "error", err)
		close(c.closed)
		return c
	}
	c.subscription = subscription
	go c.consumeInvalidations(subscription.Messages())
	return c
}

func (c *TwoLevel[K, V]) Read(ctx context.Context, key K, load func(context.Context) (V, error)) (V, error) {
	redisKey := c.redisKey(key)
	if value, ok := c.l1.Get(redisKey); ok {
		return value, nil
	}
	value, err, _ := c.flight.Do(redisKey, func() (any, error) {
		if value, ok := c.l1.Get(redisKey); ok {
			return value, nil
		}
		if c.backend != nil {
			raw, redisErr := c.backend.Get(ctx, redisKey)
			if redisErr == nil {
				var value V
				if err := c.unmarshal([]byte(raw), &value); err == nil {
					c.l1.Set(redisKey, value)
					return value, nil
				}
				c.logger.WarnContext(ctx, "cache_decode_failed", "key", redisKey)
				_ = c.backend.Delete(ctx, redisKey)
			} else if !errors.Is(redisErr, ErrCacheMiss) {
				c.logger.WarnContext(ctx, "cache_l2_read_failed", "key", redisKey, "error", redisErr)
			}
		}
		value, err := load(ctx)
		if err != nil {
			return value, err
		}
		c.l1.Set(redisKey, value)
		if c.backend != nil {
			if encoded, marshalErr := c.marshal(value); marshalErr == nil {
				if setErr := c.backend.Set(ctx, redisKey, string(encoded), c.l2TTL); setErr != nil {
					c.logger.WarnContext(ctx, "cache_l2_write_failed", "key", redisKey, "error", setErr)
				}
			} else {
				c.logger.WarnContext(ctx, "cache_encode_failed", "key", redisKey, "error", marshalErr)
			}
		}
		return value, nil
	})
	if err != nil {
		var zero V
		return zero, err
	}
	return value.(V), nil
}

func (c *TwoLevel[K, V]) Invalidate(ctx context.Context, key K) error {
	return c.invalidate(ctx, c.redisKey(key))
}

// DoubleDelete applies cache-aside invalidation around a database mutation.
// The delayed invalidation closes the read-before-write race where a slower DB
// read could otherwise repopulate an old value after the first delete.
func (c *TwoLevel[K, V]) DoubleDelete(ctx context.Context, key K, mutation func(context.Context) error) error {
	redisKey := c.redisKey(key)
	_ = c.invalidate(ctx, redisKey)
	mutationErr := mutation(ctx)
	_ = c.invalidate(ctx, redisKey)
	go c.delayedInvalidate(redisKey)
	return mutationErr
}

func (c *TwoLevel[K, V]) L1Len() int { return c.l1.Len() }

func (c *TwoLevel[K, V]) Close() error {
	c.closeOnce.Do(func() {
		close(c.stop)
		if c.subscription != nil {
			_ = c.subscription.Close()
		}
		select {
		case <-c.closed:
		case <-time.After(time.Second):
		}
	})
	return nil
}

func (c *TwoLevel[K, V]) redisKey(key K) string { return c.prefix + ":" + c.key(key) }
func (c *TwoLevel[K, V]) channel() string       { return c.prefix + ":invalidate" }

func (c *TwoLevel[K, V]) invalidate(ctx context.Context, redisKey string) error {
	c.l1.Delete(redisKey)
	if c.backend == nil {
		return nil
	}
	deleteErr := c.backend.Delete(ctx, redisKey)
	publishErr := c.backend.Publish(ctx, c.channel(), redisKey)
	return errors.Join(deleteErr, publishErr)
}

func (c *TwoLevel[K, V]) delayedInvalidate(redisKey string) {
	timer := time.NewTimer(c.doubleDeleteDelay)
	defer timer.Stop()
	select {
	case <-timer.C:
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := c.invalidate(ctx, redisKey); err != nil {
			c.logger.Warn("cache_delayed_invalidation_failed", "key", redisKey, "error", err)
		}
	case <-c.stop:
	}
}

func (c *TwoLevel[K, V]) consumeInvalidations(messages <-chan string) {
	defer close(c.closed)
	for {
		select {
		case <-c.stop:
			return
		case redisKey, ok := <-messages:
			if !ok {
				return
			}
			c.l1.Delete(redisKey)
		}
	}
}
