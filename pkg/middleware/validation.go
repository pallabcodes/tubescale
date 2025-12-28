package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ValidationRule defines a validation rule for a field
type ValidationRule struct {
	Required  bool
	Type      string // "string", "number", "boolean", "array", "object"
	MinLength int
	MaxLength int
	Pattern   string // regex pattern
}

// RequestSchema defines validation rules for request body
type RequestSchema map[string]ValidationRule

// ValidateRequest validates request body against a schema
func ValidateRequest(schema RequestSchema) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body == nil {
			if hasRequired(schema) {
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
					"error": "request body required",
					"code":  "VALIDATION_ERROR",
				})
				return
			}
			c.Next()
			return
		}

		// Read body (need to restore it after)
		bodyBytes, _ := io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		var body map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &body); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "invalid JSON",
				"code":  "PARSE_ERROR",
			})
			return
		}

		// Validate each field
		errors := validateFields(body, schema)
		if len(errors) > 0 {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error":  "validation failed",
				"code":   "VALIDATION_ERROR",
				"fields": errors,
			})
			return
		}

		// Restore body for downstream handlers
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		c.Next()
	}
}

func hasRequired(schema RequestSchema) bool {
	for _, rule := range schema {
		if rule.Required {
			return true
		}
	}
	return false
}

func validateFields(body map[string]interface{}, schema RequestSchema) map[string]string {
	errors := make(map[string]string)

	for field, rule := range schema {
		value, exists := body[field]

		if rule.Required && !exists {
			errors[field] = "field is required"
			continue
		}

		if !exists {
			continue
		}

		if rule.Type == "string" {
			str, ok := value.(string)
			if !ok {
				errors[field] = "must be a string"
				continue
			}
			if rule.MinLength > 0 && len(str) < rule.MinLength {
				errors[field] = "too short"
			}
			if rule.MaxLength > 0 && len(str) > rule.MaxLength {
				errors[field] = "too long"
			}
		}
	}

	return errors
}
