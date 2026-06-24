package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	сlient *redis.Client
}

func NewRedisCache(addr, password string, db int) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisCache{сlient: client}, nil
}

func (r *RedisCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.сlient.Set(ctx, key, value, ttl).Err()
}

func (r *RedisCache) Get(ctx context.Context, key string) (string, error) {
	val, err := r.сlient.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("key not found")
	}
	return val, err
}

func (r *RedisCache) Delete(ctx context.Context, key string) error {
	return r.сlient.Del(ctx, key).Err()
}

func (r *RedisCache) SAdd(ctx context.Context, key string, members ...interface{}) error {
	return r.сlient.SAdd(ctx, key, members...).Err()
}

func (r *RedisCache) SMembers(ctx context.Context, key string) ([]string, error) {
	return r.сlient.SMembers(ctx, key).Result()
}

func (r *RedisCache) SRem(ctx context.Context, key string, members ...interface{}) error {
	return r.сlient.SRem(ctx, key, members...).Err()
}

func (r *RedisCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return r.сlient.Expire(ctx, key, ttl).Err()
}

func (r *RedisCache) Pipeline() redis.Pipeliner {
	return r.сlient.Pipeline()
}

func (r *RedisCache) LockSlot(ctx context.Context, slotId uuid.UUID, userId uuid.UUID) error {
	key := fmt.Sprintf("slot_lock:%s", slotId)
	ok, err := r.сlient.SetNX(ctx, key, userId.String(), 10*time.Minute).Result()
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("slot %s is already locked", slotId)
	}
	return nil
}

func (r *RedisCache) UnlockSlot(ctx context.Context, slotId uuid.UUID) error {
	key := fmt.Sprintf("slot_lock:%s", slotId)
	return r.сlient.Del(ctx, key).Err()
}

func (r *RedisCache) IsSlotLocked(ctx context.Context, slotID uuid.UUID) (bool, error) {
	key := fmt.Sprintf("slot_lock:%s", slotID)
	val, err := r.сlient.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}
