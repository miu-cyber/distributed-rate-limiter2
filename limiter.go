package limiter

import (
	"context"
	_ "embed"
	"time"

	"github.com/go-redis/redis/v8"
)

//go:embed lua/token_bucket.lua
var tokenBucketLua string

type RateLimiter struct {
	client     *redis.Client
	capacity   int
	refillRate int
}

func NewRateLimiter(rdb *redis.Client, capacity, refillRate int) *RateLimiter {
	return &RateLimiter{rdb, capacity, refillRate}
}

func (l *RateLimiter) AllowRequest(ctx context.Context, userID string) bool {
	now := time.Now().Unix()
	key := "rate_limit:" + userID

	result, err := l.client.Eval(ctx, tokenBucketLua, []string{key},
		l.capacity, l.refillRate, now, 1).Result()
	if err != nil {
		return false
	}
	return result.(int64) == 1
}
