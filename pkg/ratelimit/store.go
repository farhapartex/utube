package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis_rate/v10"
	goredis "github.com/redis/go-redis/v9"
)

type Decision struct {
	Allowed    bool
	Limit      int
	Remaining  int
	RetryAfter time.Duration
	ResetAfter time.Duration
}

type Store interface {
	Allow(ctx context.Context, key string, p Policy) (Decision, error)
}

// RedisStore runs GCRA (a token bucket variant) as one atomic Lua script, so limits hold across
// every replica of a service and a client can never exceed the burst at a window boundary.
type RedisStore struct {
	limiter *redis_rate.Limiter
}

func NewRedisStore(rdb goredis.UniversalClient) *RedisStore {
	return &RedisStore{limiter: redis_rate.NewLimiter(rdb)}
}

func (s *RedisStore) Allow(ctx context.Context, key string, p Policy) (Decision, error) {
	res, err := s.limiter.Allow(ctx, key, redis_rate.Limit{Rate: p.Rate, Burst: p.Burst, Period: p.Period})
	if err != nil {
		return Decision{}, fmt.Errorf("ratelimit: %s: %w", p.Name, err)
	}
	return Decision{
		Allowed:    res.Allowed > 0,
		Limit:      p.Rate,
		Remaining:  res.Remaining,
		RetryAfter: res.RetryAfter,
		ResetAfter: res.ResetAfter,
	}, nil
}
