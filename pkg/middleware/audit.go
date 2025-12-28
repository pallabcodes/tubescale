package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AuditEvent represents a security audit event
type AuditEvent struct {
	Timestamp     time.Time         `json:"timestamp"`
	EventType     string            `json:"event_type"`
	Action        string            `json:"action"`
	UserID        string            `json:"user_id,omitempty"`
	ClientIP      string            `json:"client_ip"`
	UserAgent     string            `json:"user_agent"`
	Path          string            `json:"path"`
	Method        string            `json:"method"`
	StatusCode    int               `json:"status_code"`
	CorrelationID string            `json:"correlation_id"`
	Success       bool              `json:"success"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

// AuditLogger logs security-relevant events
func AuditLogger(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		event := AuditEvent{
			Timestamp:  start,
			EventType:  categorizeEvent(c),
			Action:     c.Request.Method + " " + c.FullPath(),
			ClientIP:   c.ClientIP(),
			UserAgent:  c.GetHeader("User-Agent"),
			Path:       c.Request.URL.Path,
			Method:     c.Request.Method,
			StatusCode: c.Writer.Status(),
			Success:    c.Writer.Status() < 400,
		}

		if uid, exists := c.Get("user_id"); exists {
			event.UserID = uid.(string)
		}
		if cid, exists := c.Get("correlation_id"); exists {
			event.CorrelationID = cid.(string)
		}

		// Log based on event type
		fields := []zap.Field{
			zap.String("event_type", event.EventType),
			zap.String("action", event.Action),
			zap.String("client_ip", event.ClientIP),
			zap.Int("status", event.StatusCode),
			zap.Bool("success", event.Success),
		}

		if event.EventType == "AUTH" || event.EventType == "SECURITY" {
			logger.Info("AUDIT", fields...)
		}
	}
}

func categorizeEvent(c *gin.Context) string {
	path := c.Request.URL.Path
	switch {
	case contains(path, "/auth/"):
		return "AUTH"
	case c.Writer.Status() == 401 || c.Writer.Status() == 403:
		return "SECURITY"
	case c.Request.Method == "DELETE":
		return "DELETE"
	case c.Request.Method == "POST" || c.Request.Method == "PUT":
		return "MUTATION"
	default:
		return "ACCESS"
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsImpl(s, substr))
}

func containsImpl(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
