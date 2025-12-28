package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisLimiter implements a distributed token bucket using Redis
type RedisLimiter struct {
	client *redis.Client
	config TokenBucketConfig
	prefix string
}

// NewRedisLimiter creates a new Redis-based rate limiter
func NewRedisLimiter(client *redis.Client, config TokenBucketConfig, prefix string) *RedisLimiter {
	if config.Rate == 0 {
		config.Rate = 10
	}
	if config.Interval == 0 {
		config.Interval = time.Second
	}
	if config.Burst == 0 {
		config.Burst = config.Rate * 2
	}
	if prefix == "" {
		prefix = "ratelimit"
	}

	return &RedisLimiter{
		client: client,
		config: config,
		prefix: prefix,
	}
}

// Lua script for atomic token bucket operation
const tokenBucketScript = `
local key = KEYS[1]
local rate = tonumber(ARGV[1])
local burst = tonumber(ARGV[2])
local interval_ms = tonumber(ARGV[3])
local requested = tonumber(ARGV[4])
local now = tonumber(ARGV[5])

-- Get current bucket state
local bucket = redis.call('HMGET', key, 'tokens', 'last_update')
local tokens = tonumber(bucket[1])
local last_update = tonumber(bucket[2])

-- Initialize if new
if tokens == nil then
    tokens = burst
    last_update = now
end

-- Calculate token refill
local elapsed = now - last_update
local refill = rate * elapsed / interval_ms
tokens = math.min(burst, tokens + refill)

-- Check if enough tokens
local allowed = 0
if tokens >= requested then
    tokens = tokens - requested
    allowed = 1
end

-- Update bucket
redis.call('HMSET', key, 'tokens', tokens, 'last_update', now)
redis.call('EXPIRE', key, 3600)

return {allowed, math.floor(tokens)}
`

// Allow checks if a single request is allowed
func (l *RedisLimiter) Allow(ctx context.Context, key string) (bool, error) {
	return l.AllowN(ctx, key, 1)
}

// AllowN checks if N requests are allowed
func (l *RedisLimiter) AllowN(ctx context.Context, key string, n int) (bool, error) {
	redisKey := fmt.Sprintf("%s:%s", l.prefix, key)
	now := time.Now().UnixMilli()

	result, err := l.client.Eval(ctx, tokenBucketScript, []string{redisKey},
		l.config.Rate,
		l.config.Burst,
		l.config.Interval.Milliseconds(),
		n,
		now,
	).Result()

	if err != nil {
		return false, fmt.Errorf("redis rate limit error: %w", err)
	}

	values, ok := result.([]interface{})
	if !ok || len(values) < 1 {
		return false, fmt.Errorf("unexpected redis response")
	}

	allowed, ok := values[0].(int64)
	if !ok {
		return false, fmt.Errorf("unexpected redis response type")
	}

	return allowed == 1, nil
}

// Remaining returns the remaining tokens for a key
func (l *RedisLimiter) Remaining(ctx context.Context, key string) (int, error) {
	redisKey := fmt.Sprintf("%s:%s", l.prefix, key)
	
	result, err := l.client.HGet(ctx, redisKey, "tokens").Result()
	if err == redis.Nil {
		return l.config.Burst, nil
	}
	if err != nil {
		return 0, err
	}

	var tokens float64
	fmt.Sscanf(result, "%f", &tokens)
	return int(tokens), nil
}
