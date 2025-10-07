package redislock

import (
	"context"
	"time"

	"github.com/bsm/redislock"
	"github.com/go-redis/redis/v8"
)

type Locker struct {
	client *redis.Client
	locker *redislock.Client
}

func NewLocker(client *redis.Client) *Locker {
	return &Locker{client: client, locker: redislock.New(client)}
}

func (l *Locker) Obtain(ctx context.Context, key string, ttl time.Duration) (*redislock.Lock, error) {
	return l.locker.Obtain(ctx, key, ttl, nil)
}
