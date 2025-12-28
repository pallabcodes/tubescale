package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// TransformConfig configures request/response transformation
type TransformConfig struct {
	// Headers to add to upstream requests
	AddRequestHeaders map[string]string
	// Headers to remove from upstream requests
	RemoveRequestHeaders []string
	// Headers to add to downstream responses
	AddResponseHeaders map[string]string
	// Header renaming (oldName -> newName)
	RenameHeaders map[string]string
}

// RequestTransform transforms outgoing requests to upstream services
func RequestTransform(cfg TransformConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Add headers
		for key, value := range cfg.AddRequestHeaders {
			c.Request.Header.Set(key, value)
		}

		// Remove headers
		for _, key := range cfg.RemoveRequestHeaders {
			c.Request.Header.Del(key)
		}

		// Rename headers
		for oldName, newName := range cfg.RenameHeaders {
			if val := c.Request.Header.Get(oldName); val != "" {
				c.Request.Header.Set(newName, val)
				c.Request.Header.Del(oldName)
			}
		}

		c.Next()
	}
}

// ResponseTransform transforms responses from upstream services
func ResponseTransform(cfg TransformConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next() // Process request first

		// Add response headers
		for key, value := range cfg.AddResponseHeaders {
			c.Header(key, value)
		}
	}
}

// SecurityHeaders adds common security headers
func SecurityHeaders() gin.HandlerFunc {
	return ResponseTransform(TransformConfig{
		AddResponseHeaders: map[string]string{
			"X-Content-Type-Options":    "nosniff",
			"X-Frame-Options":           "DENY",
			"X-XSS-Protection":          "1; mode=block",
			"Strict-Transport-Security": "max-age=31536000; includeSubDomains",
			"Cache-Control":             "no-store",
		},
	})
}

// CORS adds CORS headers
func CORS(allowedOrigins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")

		// Check if origin is allowed
		allowed := false
		for _, o := range allowedOrigins {
			if o == "*" || o == origin {
				allowed = true
				break
			}
		}

		if allowed {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Correlation-ID")
			c.Header("Access-Control-Max-Age", "86400")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// StripPrefix removes a prefix from the URL path before forwarding
func StripPrefix(prefix string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, prefix) {
			c.Request.URL.Path = strings.TrimPrefix(c.Request.URL.Path, prefix)
			if c.Request.URL.Path == "" {
				c.Request.URL.Path = "/"
			}
		}
		c.Next()
	}
}
