package ratelimit

import (
	"context"
	"sync"
	"time"
)

// Limiter is the interface for rate limiters
type Limiter interface {
	// Allow checks if a request is allowed
	Allow(ctx context.Context, key string) (bool, error)
	// AllowN checks if N requests are allowed
	AllowN(ctx context.Context, key string, n int) (bool, error)
	// Remaining returns remaining tokens for a key
	Remaining(ctx context.Context, key string) (int, error)
}

// TokenBucketConfig configures the token bucket
type TokenBucketConfig struct {
	// Rate is the number of tokens added per interval
	Rate int
	// Interval is the time between token additions
	Interval time.Duration
	// Burst is the maximum tokens that can be accumulated
	Burst int
}

// DefaultConfig returns sensible defaults (10 requests/second, burst of 20)
func DefaultConfig() TokenBucketConfig {
	return TokenBucketConfig{
		Rate:     10,
		Interval: time.Second,
		Burst:    20,
	}
}

// bucket represents a single token bucket
type bucket struct {
	tokens     float64
	lastUpdate time.Time
}

// InMemoryLimiter implements a token bucket rate limiter using in-memory storage
type InMemoryLimiter struct {
	config  TokenBucketConfig
	buckets map[string]*bucket
	mu      sync.RWMutex
}

// NewInMemoryLimiter creates a new in-memory rate limiter
func NewInMemoryLimiter(config TokenBucketConfig) *InMemoryLimiter {
	if config.Rate == 0 {
		config.Rate = 10
	}
	if config.Interval == 0 {
		config.Interval = time.Second
	}
	if config.Burst == 0 {
		config.Burst = config.Rate * 2
	}

	return &InMemoryLimiter{
		config:  config,
		buckets: make(map[string]*bucket),
	}
}

// Allow checks if a single request is allowed
func (l *InMemoryLimiter) Allow(ctx context.Context, key string) (bool, error) {
	return l.AllowN(ctx, key, 1)
}

// AllowN checks if N requests are allowed
func (l *InMemoryLimiter) AllowN(ctx context.Context, key string, n int) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	b, exists := l.buckets[key]
	if !exists {
		b = &bucket{
			tokens:     float64(l.config.Burst),
			lastUpdate: now,
		}
		l.buckets[key] = b
	}

	// Refill tokens based on elapsed time
	elapsed := now.Sub(b.lastUpdate)
	refill := float64(l.config.Rate) * elapsed.Seconds() / l.config.Interval.Seconds()
	b.tokens = min(float64(l.config.Burst), b.tokens+refill)
	b.lastUpdate = now

	// Check if enough tokens
	if b.tokens >= float64(n) {
		b.tokens -= float64(n)
		return true, nil
	}

	return false, nil
}

// Remaining returns the remaining tokens for a key
func (l *InMemoryLimiter) Remaining(ctx context.Context, key string) (int, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	b, exists := l.buckets[key]
	if !exists {
		return l.config.Burst, nil
	}

	// Calculate current tokens
	elapsed := time.Since(b.lastUpdate)
	refill := float64(l.config.Rate) * elapsed.Seconds() / l.config.Interval.Seconds()
	tokens := min(float64(l.config.Burst), b.tokens+refill)

	return int(tokens), nil
}

// Cleanup removes expired buckets
func (l *InMemoryLimiter) Cleanup(maxAge time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	for key, b := range l.buckets {
		if now.Sub(b.lastUpdate) > maxAge {
			delete(l.buckets, key)
		}
	}
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
