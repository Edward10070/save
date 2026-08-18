package im

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const DefaultPresenceTTL = 75 * time.Second

// PresenceStore keeps connection leases shared by IM gateway replicas.
// Implementations must treat a connection ID as an independent lease so that
// closing one browser tab does not mark a user with another tab offline.
type PresenceStore interface {
	SetOnline(context.Context, string, string) error
	SetOffline(context.Context, string, string) error
	IsOnline(context.Context, string) (bool, error)
}

type RedisPresenceStore struct {
	client redis.UniversalClient
	prefix string
	ttl    time.Duration
}

func NewRedisPresenceStore(client redis.UniversalClient, prefix string, ttl time.Duration) *RedisPresenceStore {
	if prefix == "" {
		prefix = "riskmesh:im:presence"
	}
	if ttl <= 0 {
		ttl = DefaultPresenceTTL
	}
	return &RedisPresenceStore{client: client, prefix: prefix, ttl: ttl}
}

func (s *RedisPresenceStore) SetOnline(ctx context.Context, userID, connectionID string) error {
	if s == nil || s.client == nil || userID == "" || connectionID == "" {
		return nil
	}
	key := s.key(userID)
	pipe := s.client.TxPipeline()
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(time.Now().UnixMilli()), Member: connectionID})
	pipe.Expire(ctx, key, s.ttl)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *RedisPresenceStore) SetOffline(ctx context.Context, userID, connectionID string) error {
	if s == nil || s.client == nil || userID == "" || connectionID == "" {
		return nil
	}
	return s.client.ZRem(ctx, s.key(userID), connectionID).Err()
}

func (s *RedisPresenceStore) IsOnline(ctx context.Context, userID string) (bool, error) {
	if s == nil || s.client == nil || userID == "" {
		return false, nil
	}
	key := s.key(userID)
	cutoff := time.Now().Add(-s.ttl).UnixMilli()
	pipe := s.client.TxPipeline()
	pipe.ZRemRangeByScore(ctx, key, "-inf", fmt.Sprintf("%d", cutoff))
	count := pipe.ZCard(ctx, key)
	if _, err := pipe.Exec(ctx); err != nil && !errors.Is(err, redis.Nil) {
		return false, err
	}
	return count.Val() > 0, nil
}

func (s *RedisPresenceStore) key(userID string) string { return s.prefix + ":" + userID }
