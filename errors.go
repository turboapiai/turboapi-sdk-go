package turboapi

import (
	"fmt"
)

// TurboAPIError is the base error type for all SDK errors.
type TurboAPIError struct {
	Message    string
	StatusCode int
	ErrorCode  string
	Details    map[string]interface{}
	RequestID  string
}

func (e *TurboAPIError) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("[%s] %s (request: %s)", e.ErrorCode, e.Message, e.RequestID)
	}
	return fmt.Sprintf("[%s] %s", e.ErrorCode, e.Message)
}

// typed error constructors used by fromAPIError.

type AuthenticationError struct{ TurboAPIError }

func (e *AuthenticationError) Error() string { return e.TurboAPIError.Error() }

type RateLimitError struct{ TurboAPIError }

func (e *RateLimitError) Error() string { return e.TurboAPIError.Error() }

// RetryAfter returns the retry-after duration in seconds, if provided.
func (e *RateLimitError) RetryAfter() int {
	if e.Details != nil {
		if v, ok := e.Details["retry_after"].(float64); ok {
			return int(v)
		}
	}
	return 0
}

type NotFoundError struct{ TurboAPIError }

func (e *NotFoundError) Error() string { return e.TurboAPIError.Error() }

type ValidationError struct{ TurboAPIError }

func (e *ValidationError) Error() string { return e.TurboAPIError.Error() }

type TaskError struct{ TurboAPIError }

func (e *TaskError) Error() string { return e.TurboAPIError.Error() }

type ServerError struct{ TurboAPIError }

func (e *ServerError) Error() string { return e.TurboAPIError.Error() }

type NetworkError struct{ TurboAPIError }

func (e *NetworkError) Error() string { return e.TurboAPIError.Error() }

type TimeoutError struct{ TurboAPIError }

func (e *TimeoutError) Error() string { return e.TurboAPIError.Error() }

// fromAPIError constructs the appropriate typed error from an API error response.
func fromAPIError(statusCode int, errResp responseError, meta *responseMeta) error {
	base := TurboAPIError{
		Message:    errResp.Message,
		StatusCode: statusCode,
		ErrorCode:  errResp.Code,
		Details:    errResp.Details,
	}
	if meta != nil {
		base.RequestID = meta.RequestID
	}

	switch errResp.Code {
	case "UNAUTHORIZED", "AUTH_TOKEN_EXPIRED", "AUTH_INVALID_TOKEN", "AUTH_DISABLED", "FORBIDDEN":
		return &AuthenticationError{base}
	case "NOT_FOUND", "API_NOT_FOUND", "USER_NOT_FOUND":
		return &NotFoundError{base}
	case "RATE_LIMITED", "RATE_LIMIT":
		return &RateLimitError{base}
	case "VALIDATION_ERROR", "BAD_REQUEST":
		return &ValidationError{base}
	case "CALL_FAILED", "POINTS_INSUFFICIENT":
		return &TaskError{base}
	case "INTERNAL_ERROR":
		return &ServerError{base}
	}

	// Fallback: prefix matching
	switch {
	case len(errResp.Code) >= 5 && errResp.Code[:5] == "AUTH_":
		return &AuthenticationError{base}
	case len(errResp.Code) >= 5 && errResp.Code[:5] == "CALL_":
		return &TaskError{base}
	case len(errResp.Code) >= 8 && errResp.Code[:8] == "INTERNAL":
		return &ServerError{base}
	}

	return &TurboAPIError{
		Message:    errResp.Message,
		StatusCode: statusCode,
		ErrorCode:  errResp.Code,
		Details:    errResp.Details,
		RequestID:  base.RequestID,
	}
}
