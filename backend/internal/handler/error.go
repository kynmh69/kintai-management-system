// Package handler contains HTTP handlers.
package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// ErrorCode represents an API error code.
type ErrorCode string

const (
	// ErrCodeValidation indicates a validation error.
	ErrCodeValidation ErrorCode = "VALIDATION_ERROR"
	// ErrCodeUnauthorized indicates an authentication error.
	ErrCodeUnauthorized ErrorCode = "UNAUTHORIZED"
	// ErrCodeForbidden indicates an authorization error.
	ErrCodeForbidden ErrorCode = "FORBIDDEN"
	// ErrCodeNotFound indicates a resource not found error.
	ErrCodeNotFound ErrorCode = "NOT_FOUND"
	// ErrCodeConflict indicates a resource conflict error.
	ErrCodeConflict ErrorCode = "CONFLICT"
	// ErrCodeInternal indicates an internal server error.
	ErrCodeInternal ErrorCode = "INTERNAL_ERROR"
	// ErrCodeBadRequest indicates a bad request error.
	ErrCodeBadRequest ErrorCode = "BAD_REQUEST"
	// ErrCodeAlreadyClockedIn indicates already clocked in.
	ErrCodeAlreadyClockedIn ErrorCode = "ALREADY_CLOCKED_IN"
	// ErrCodeNotClockedIn indicates not clocked in.
	ErrCodeNotClockedIn ErrorCode = "NOT_CLOCKED_IN"
	// ErrCodeAlreadyClockedOut indicates already clocked out.
	ErrCodeAlreadyClockedOut ErrorCode = "ALREADY_CLOCKED_OUT"
)

// ErrorResponse represents an API error response.
type ErrorResponse struct {
	Error   string    `json:"error"`
	Code    ErrorCode `json:"code"`
	Details any       `json:"details,omitempty"`
}

// NewErrorResponse creates a new error response.
func NewErrorResponse(code ErrorCode, message string) *ErrorResponse {
	return &ErrorResponse{
		Error: message,
		Code:  code,
	}
}

// WithDetails adds details to the error response.
func (e *ErrorResponse) WithDetails(details any) *ErrorResponse {
	e.Details = details
	return e
}

// ValidationError returns a validation error response.
func ValidationError(c echo.Context, message string, details any) error {
	resp := NewErrorResponse(ErrCodeValidation, message).WithDetails(details)
	return c.JSON(http.StatusBadRequest, resp)
}

// UnauthorizedError returns an unauthorized error response.
func UnauthorizedError(c echo.Context, message string) error {
	if message == "" {
		message = "Authentication required"
	}
	return c.JSON(http.StatusUnauthorized, NewErrorResponse(ErrCodeUnauthorized, message))
}

// ForbiddenError returns a forbidden error response.
func ForbiddenError(c echo.Context, message string) error {
	if message == "" {
		message = "Access denied"
	}
	return c.JSON(http.StatusForbidden, NewErrorResponse(ErrCodeForbidden, message))
}

// NotFoundError returns a not found error response.
func NotFoundError(c echo.Context, message string) error {
	if message == "" {
		message = "Resource not found"
	}
	return c.JSON(http.StatusNotFound, NewErrorResponse(ErrCodeNotFound, message))
}

// ConflictError returns a conflict error response.
func ConflictError(c echo.Context, message string) error {
	return c.JSON(http.StatusConflict, NewErrorResponse(ErrCodeConflict, message))
}

// InternalError returns an internal server error response.
func InternalError(c echo.Context, message string) error {
	if message == "" {
		message = "Internal server error"
	}
	return c.JSON(http.StatusInternalServerError, NewErrorResponse(ErrCodeInternal, message))
}

// BadRequestError returns a bad request error response.
func BadRequestError(c echo.Context, message string) error {
	return c.JSON(http.StatusBadRequest, NewErrorResponse(ErrCodeBadRequest, message))
}

// AlreadyClockedInError returns an already clocked in error response.
func AlreadyClockedInError(c echo.Context) error {
	return c.JSON(http.StatusConflict, NewErrorResponse(ErrCodeAlreadyClockedIn, "Already clocked in"))
}

// NotClockedInError returns a not clocked in error response.
func NotClockedInError(c echo.Context) error {
	return c.JSON(http.StatusConflict, NewErrorResponse(ErrCodeNotClockedIn, "Not clocked in"))
}

// AlreadyClockedOutError returns an already clocked out error response.
func AlreadyClockedOutError(c echo.Context) error {
	return c.JSON(http.StatusConflict, NewErrorResponse(ErrCodeAlreadyClockedOut, "Already clocked out"))
}
