package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/tubescale/pkg/errors"
)

// JWTConfig configures the JWT middleware
type JWTConfig struct {
	// Secret is the JWT signing secret
	Secret string
	// SkipPaths are paths that don't require authentication
	SkipPaths []string
	// TokenLookup is where to look for the token (default: "header:Authorization")
	TokenLookup string
	// ContextKey is the key to store user info in context
	ContextKey string
}

// Claims represents JWT claims
type Claims struct {
	UserID uint64 `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// JWTAuth returns a JWT authentication middleware
func JWTAuth(cfg JWTConfig) gin.HandlerFunc {
	if cfg.ContextKey == "" {
		cfg.ContextKey = "user"
	}

	skipMap := make(map[string]bool)
	for _, path := range cfg.SkipPaths {
		skipMap[path] = true
	}

	return func(c *gin.Context) {
		// Check if path should be skipped
		if skipMap[c.Request.URL.Path] {
			c.Next()
			return
		}

		// Also skip paths with wildcards
		for skipPath := range skipMap {
			if strings.HasSuffix(skipPath, "*") {
				prefix := strings.TrimSuffix(skipPath, "*")
				if strings.HasPrefix(c.Request.URL.Path, prefix) {
					c.Next()
					return
				}
			}
		}

		// Extract token
		tokenString := extractToken(c)
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, errors.Unauthenticated("missing token"))
			return
		}

		// Parse and validate token
		token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.Unauthenticated("invalid signing method")
			}
			return []byte(cfg.Secret), nil
		})

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, errors.Unauthenticated("invalid token"))
			return
		}

		claims, ok := token.Claims.(*Claims)
		if !ok || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, errors.Unauthenticated("invalid claims"))
			return
		}

		// Store claims in context
		c.Set(cfg.ContextKey, claims)
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)

		c.Next()
	}
}

func extractToken(c *gin.Context) string {
	// Try Authorization header first
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			return parts[1]
		}
	}

	// Try query parameter
	if token := c.Query("token"); token != "" {
		return token
	}

	// Try cookie
	if token, err := c.Cookie("token"); err == nil {
		return token
	}

	return ""
}

// GetClaims extracts JWT claims from context
func GetClaims(c *gin.Context) (*Claims, bool) {
	claims, exists := c.Get("user")
	if !exists {
		return nil, false
	}
	return claims.(*Claims), true
}

// RequireRole checks if user has a required role (placeholder for RBAC)
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Placeholder: In production, check user roles from claims or database
		c.Next()
	}
}
