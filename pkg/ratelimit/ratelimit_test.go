package ratelimit_test

import (
	"context"
	"testing"
	"time"

	"github.com/tubescale/pkg/ratelimit"
)

func TestTokenBucket_Allow(t *testing.T) {
	limiter := ratelimit.NewInMemoryLimiter(ratelimit.TokenBucketConfig{
		Rate:     5,
		Interval: time.Second,
		Burst:    5,
	})

	ctx := context.Background()
	key := "test-user"

	// Should allow burst requests
	for i := 0; i < 5; i++ {
		allowed, err := limiter.Allow(ctx, key)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		if !allowed {
			t.Fatalf("Request %d should be allowed", i)
		}
	}

	// 6th request should be denied
	allowed, err := limiter.Allow(ctx, key)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("6th request should be denied")
	}
}

func TestTokenBucket_Refill(t *testing.T) {
	limiter := ratelimit.NewInMemoryLimiter(ratelimit.TokenBucketConfig{
		Rate:     10,
		Interval: 100 * time.Millisecond,
		Burst:    2,
	})

	ctx := context.Background()
	key := "test-user"

	// Use all tokens
	limiter.Allow(ctx, key)
	limiter.Allow(ctx, key)

	// Should be denied
	allowed, _ := limiter.Allow(ctx, key)
	if allowed {
		t.Fatal("Should be denied after burst")
	}

	// Wait for refill
	time.Sleep(150 * time.Millisecond)

	// Should be allowed again
	allowed, _ = limiter.Allow(ctx, key)
	if !allowed {
		t.Fatal("Should be allowed after refill")
	}
}

func TestTokenBucket_MultipleKeys(t *testing.T) {
	limiter := ratelimit.NewInMemoryLimiter(ratelimit.TokenBucketConfig{
		Rate:     2,
		Interval: time.Second,
		Burst:    2,
	})

	ctx := context.Background()

	// Exhaust user1's tokens
	limiter.Allow(ctx, "user1")
	limiter.Allow(ctx, "user1")
	allowed, _ := limiter.Allow(ctx, "user1")
	if allowed {
		t.Fatal("user1 should be rate limited")
	}

	// user2 should still have tokens
	allowed, _ = limiter.Allow(ctx, "user2")
	if !allowed {
		t.Fatal("user2 should be allowed")
	}
}

func TestTokenBucket_Remaining(t *testing.T) {
	limiter := ratelimit.NewInMemoryLimiter(ratelimit.TokenBucketConfig{
		Rate:     5,
		Interval: time.Second,
		Burst:    10,
	})

	ctx := context.Background()
	key := "test-user"

	remaining, err := limiter.Remaining(ctx, key)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if remaining != 10 {
		t.Fatalf("Expected 10 remaining, got %d", remaining)
	}

	// Use some tokens
	limiter.Allow(ctx, key)
	limiter.Allow(ctx, key)

	remaining, _ = limiter.Remaining(ctx, key)
	if remaining != 8 {
		t.Fatalf("Expected 8 remaining, got %d", remaining)
	}
}
