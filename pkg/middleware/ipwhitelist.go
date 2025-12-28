package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// IPWhitelistConfig configures IP whitelisting
type IPWhitelistConfig struct {
	// Allowed CIDRs (e.g., "10.0.0.0/8", "192.168.1.0/24")
	AllowedCIDRs []string
	// Allowed specific IPs
	AllowedIPs []string
	// TrustProxy enables X-Forwarded-For header parsing
	TrustProxy bool
	// SkipPaths are paths that bypass IP check (e.g., health checks)
	SkipPaths []string
}

// IPWhitelist returns middleware that restricts access by IP
func IPWhitelist(cfg IPWhitelistConfig) gin.HandlerFunc {
	// Parse CIDRs
	var networks []*net.IPNet
	for _, cidr := range cfg.AllowedCIDRs {
		_, network, err := net.ParseCIDR(cidr)
		if err == nil {
			networks = append(networks, network)
		}
	}

	// Parse individual IPs
	allowedSet := make(map[string]bool)
	for _, ip := range cfg.AllowedIPs {
		allowedSet[ip] = true
	}

	skipSet := make(map[string]bool)
	for _, path := range cfg.SkipPaths {
		skipSet[path] = true
	}

	return func(c *gin.Context) {
		// Skip health checks
		if skipSet[c.Request.URL.Path] {
			c.Next()
			return
		}

		clientIP := getClientIP(c, cfg.TrustProxy)

		// Check exact IP match
		if allowedSet[clientIP] {
			c.Next()
			return
		}

		// Check CIDR match
		ip := net.ParseIP(clientIP)
		if ip != nil {
			for _, network := range networks {
				if network.Contains(ip) {
					c.Next()
					return
				}
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": "IP not allowed",
			"code":  "IP_BLOCKED",
		})
	}
}

func getClientIP(c *gin.Context, trustProxy bool) string {
	if trustProxy {
		if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
			ips := strings.Split(xff, ",")
			return strings.TrimSpace(ips[0])
		}
		if xri := c.GetHeader("X-Real-IP"); xri != "" {
			return xri
		}
	}
	ip, _, _ := net.SplitHostPort(c.Request.RemoteAddr)
	return ip
}
