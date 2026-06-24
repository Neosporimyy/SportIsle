package cache

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Cache interface {
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
	SAdd(ctx context.Context, key string, members ...interface{}) error
	SMembers(ctx context.Context, key string) ([]string, error)
	SRem(ctx context.Context, key string, members ...interface{}) error
	Expire(ctx context.Context, key string, ttl time.Duration) error
	Pipeline() redis.Pipeliner
	LockSlot(ctx context.Context, slotId uuid.UUID, userId uuid.UUID) error
	UnlockSlot(ctx context.Context, slotId uuid.UUID) error
	IsSlotLocked(ctx context.Context, slotID uuid.UUID) (bool, error)
}
