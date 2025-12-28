package middleware

import (
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
)

// APIVersionConfig configures API versioning
type APIVersionConfig struct {
	DefaultVersion string
	Versions       []string // Supported versions: ["v1", "v2"]
	Deprecated     []string // Deprecated versions (still work, but warn)
}

// APIVersion extracts and validates API version from URL or header
func APIVersion(cfg APIVersionConfig) gin.HandlerFunc {
	versionSet := make(map[string]bool)
	for _, v := range cfg.Versions {
		versionSet[v] = true
	}
	deprecatedSet := make(map[string]bool)
	for _, v := range cfg.Deprecated {
		deprecatedSet[v] = true
	}

	versionRegex := regexp.MustCompile(`^/api/(v\d+)/`)

	return func(c *gin.Context) {
		var version string

		// 1. Try URL path: /api/v1/...
		if matches := versionRegex.FindStringSubmatch(c.Request.URL.Path); len(matches) > 1 {
			version = matches[1]
		}

		// 2. Try header: X-API-Version
		if version == "" {
			version = c.GetHeader("X-API-Version")
		}

		// 3. Try query param: ?version=v1
		if version == "" {
			version = c.Query("version")
		}

		// 4. Default
		if version == "" {
			version = cfg.DefaultVersion
		}

		// Validate version
		if !versionSet[version] {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "unsupported API version",
				"code":  "INVALID_VERSION",
				"supported": cfg.Versions,
			})
			return
		}

		// Warn if deprecated
		if deprecatedSet[version] {
			c.Header("X-API-Deprecated", "true")
			c.Header("X-API-Sunset", "2025-06-01")
		}

		c.Set("api_version", version)
		c.Next()
	}
}

// GetAPIVersion returns the current API version from context
func GetAPIVersion(c *gin.Context) string {
	if v, exists := c.Get("api_version"); exists {
		return v.(string)
	}
	return "v1"
}