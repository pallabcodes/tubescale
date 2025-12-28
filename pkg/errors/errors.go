package errors

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Code represents an application error code
type Code string

const (
	CodeOK                 Code = "OK"
	CodeCancelled          Code = "CANCELLED"
	CodeUnknown            Code = "UNKNOWN"
	CodeInvalidInput       Code = "INVALID_INPUT"
	CodeNotFound           Code = "NOT_FOUND"
	CodeAlreadyExists      Code = "ALREADY_EXISTS"
	CodePermissionDenied   Code = "PERMISSION_DENIED"
	CodeUnauthenticated    Code = "UNAUTHENTICATED"
	CodeResourceExhausted  Code = "RESOURCE_EXHAUSTED"
	CodeFailedPrecondition Code = "FAILED_PRECONDITION"
	CodeAborted            Code = "ABORTED"
	CodeInternal           Code = "INTERNAL"
	CodeUnavailable        Code = "UNAVAILABLE"
	CodeTimeout            Code = "TIMEOUT"
	CodeCircuitOpen        Code = "CIRCUIT_OPEN"
	CodeRateLimited        Code = "RATE_LIMITED"
)

// HTTPStatus maps error codes to HTTP status codes
func (c Code) HTTPStatus() int {
	statusMap := map[Code]int{
		CodeOK:            http.StatusOK,
		CodeInvalidInput:  http.StatusBadRequest,
		CodeNotFound:      http.StatusNotFound,
		CodeAlreadyExists: http.StatusConflict,
		CodeUnauthenticated: http.StatusUnauthorized,
		CodePermissionDenied: http.StatusForbidden,
		CodeRateLimited:   http.StatusTooManyRequests,
		CodeInternal:      http.StatusInternalServerError,
		CodeUnavailable:   http.StatusServiceUnavailable,
		CodeCircuitOpen:   http.StatusServiceUnavailable,
		CodeTimeout:       http.StatusGatewayTimeout,
	}
	if status, ok := statusMap[c]; ok {
		return status
	}
	return http.StatusInternalServerError
}

// AppError represents a structured application error
type AppError struct {
	Code          Code              `json:"code"`
	Message       string            `json:"message"`
	Details       string            `json:"details,omitempty"`
	CorrelationID string            `json:"correlation_id,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	cause         error
}

func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("[%s] %s: %s", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error       { return e.cause }
func (e *AppError) HTTPStatus() int     { return e.Code.HTTPStatus() }
func (e *AppError) ToJSON() []byte      { data, _ := json.Marshal(e); return data }
