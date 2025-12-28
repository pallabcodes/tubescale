package errors

import "fmt"

// New creates a new AppError
func New(code Code, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// Newf creates a new AppError with formatted message
func Newf(code Code, format string, args ...interface{}) *AppError {
	return &AppError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// Wrap wraps an existing error with AppError
func Wrap(code Code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Details: err.Error(), cause: err}
}

// WithCorrelationID adds correlation ID to the error
func (e *AppError) WithCorrelationID(id string) *AppError {
	e.CorrelationID = id
	return e
}

// WithMetadata adds metadata to the error
func (e *AppError) WithMetadata(key, value string) *AppError {
	if e.Metadata == nil {
		e.Metadata = make(map[string]string)
	}
	e.Metadata[key] = value
	return e
}

// Common error constructors
func NotFound(resource string) *AppError {
	return Newf(CodeNotFound, "%s not found", resource)
}

func InvalidInput(field, reason string) *AppError {
	return New(CodeInvalidInput, reason).WithMetadata("field", field)
}

func Internal(message string) *AppError { return New(CodeInternal, message) }
func Unauthenticated(message string) *AppError { return New(CodeUnauthenticated, message) }
func PermissionDenied(message string) *AppError { return New(CodePermissionDenied, message) }
func RateLimited(message string) *AppError { return New(CodeRateLimited, message) }
func CircuitOpen(service string) *AppError { return Newf(CodeCircuitOpen, "service %s unavailable", service) }
func Timeout(operation string) *AppError { return Newf(CodeTimeout, "%s timed out", operation) }

// IsCode checks if an error has a specific code
func IsCode(err error, code Code) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code == code
	}
	return false
}

// GetCode extracts the error code
func GetCode(err error) Code {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code
	}
	return CodeUnknown
}
