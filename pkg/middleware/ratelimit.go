package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tubescale/pkg/ratelimit"
)

// RateLimitConfig configures the rate limit middleware
type RateLimitConfig struct {
	// Limiter is the rate limiter to use
	Limiter ratelimit.Limiter
	// KeyFunc extracts the rate limit key from the request (default: IP)
	KeyFunc func(c *gin.Context) string
	// ErrorHandler handles rate limit exceeded errors
	ErrorHandler func(c *gin.Context)
}

// DefaultKeyFunc uses client IP as the rate limit key
func DefaultKeyFunc(c *gin.Context) string {
	return c.ClientIP()
}

// DefaultErrorHandler returns a 429 response
func DefaultErrorHandler(c *gin.Context) {
	c.JSON(http.StatusTooManyRequests, gin.H{
		"error":   "Rate limit exceeded",
		"code":    "RATE_LIMITED",
		"message": "Too many requests. Please try again later.",
	})
}

// RateLimit returns a Gin middleware that enforces rate limiting
func RateLimit(cfg RateLimitConfig) gin.HandlerFunc {
	if cfg.KeyFunc == nil {
		cfg.KeyFunc = DefaultKeyFunc
	}
	if cfg.ErrorHandler == nil {
		cfg.ErrorHandler = DefaultErrorHandler
	}

	return func(c *gin.Context) {
		key := cfg.KeyFunc(c)
		allowed, err := cfg.Limiter.Allow(c.Request.Context(), key)
		
		if err != nil {
			// On error, allow the request (fail open)
			c.Next()
			return
		}

		if !allowed {
			cfg.ErrorHandler(c)
			c.Abort()
			return
		}

		c.Next()
	}
}

// UserRateLimit creates a rate limiter that uses user ID as the key
func UserRateLimit(limiter ratelimit.Limiter) gin.HandlerFunc {
	return RateLimit(RateLimitConfig{
		Limiter: limiter,
		KeyFunc: func(c *gin.Context) string {
			// Try to get user ID from context (set by auth middleware)
			if userID, exists := c.Get("user_id"); exists {
				return userID.(string)
			}
			// Fall back to IP
			return c.ClientIP()
		},
	})
}
