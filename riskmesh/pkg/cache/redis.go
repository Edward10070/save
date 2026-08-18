package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrCacheMiss = errors.New("cache miss")

type Subscription interface {
	Messages() <-chan string
	Close() error
}

type Backend interface {
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string, time.Duration) error
	Delete(context.Context, ...string) error
	Publish(context.Context, string, string) error
	Subscribe(context.Context, string) (Subscription, error)
}

type RedisBackend struct {
	client redis.UniversalClient
}

func NewRedisBackend(client redis.UniversalClient) *RedisBackend {
	return &RedisBackend{client: client}
}

func (r *RedisBackend) Get(ctx context.Context, key string) (string, error) {
	value, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrCacheMiss
	}
	return value, err
}

func (r *RedisBackend) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

func (r *RedisBackend) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return r.client.Del(ctx, keys...).Err()
}

func (r *RedisBackend) Publish(ctx context.Context, channel, value string) error {
	return r.client.Publish(ctx, channel, value).Err()
}

func (r *RedisBackend) Subscribe(ctx context.Context, channel string) (Subscription, error) {
	pubsub := r.client.Subscribe(ctx, channel)
	return &redisSubscription{pubsub: pubsub, messages: pubsub.Channel()}, nil
}

type redisSubscription struct {
	pubsub   *redis.PubSub
	messages <-chan *redis.Message
}

func (s *redisSubscription) Messages() <-chan string {
	result := make(chan string)
	go func() {
		defer close(result)
		for message := range s.messages {
			result <- message.Payload
		}
	}()
	return result
}

func (s *redisSubscription) Close() error { return s.pubsub.Close() }
