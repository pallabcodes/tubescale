package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIKeyConfig configures API key authentication
type APIKeyConfig struct {
	// Keys is a map of API key -> service name
	Keys map[string]string
	// HeaderName is the header to look for (default: X-API-Key)
	HeaderName string
	// SkipPaths are paths that don't require API key
	SkipPaths []string
}

// APIKeyAuth validates API keys for machine-to-machine auth
func APIKeyAuth(cfg APIKeyConfig) gin.HandlerFunc {
	if cfg.HeaderName == "" {
		cfg.HeaderName = "X-API-Key"
	}

	skipSet := make(map[string]bool)
	for _, path := range cfg.SkipPaths {
		skipSet[path] = true
	}

	return func(c *gin.Context) {
		if skipSet[c.Request.URL.Path] {
			c.Next()
			return
		}

		apiKey := c.GetHeader(cfg.HeaderName)
		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "API key required",
				"code":  "API_KEY_MISSING",
			})
			return
		}

		// Constant-time comparison to prevent timing attacks
		var serviceName string
		var found bool
		for key, name := range cfg.Keys {
			if subtle.ConstantTimeCompare([]byte(apiKey), []byte(key)) == 1 {
				serviceName = name
				found = true
				break
			}
		}

		if !found {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid API key",
				"code":  "API_KEY_INVALID",
			})
			return
		}

		c.Set("api_key_service", serviceName)
		c.Next()
	}
}

// GetAPIKeyService returns the authenticated service name
func GetAPIKeyService(c *gin.Context) string {
	if svc, exists := c.Get("api_key_service"); exists {
		return svc.(string)
	}
	return ""
}
