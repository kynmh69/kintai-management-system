// Package middleware provides HTTP middleware components
package middleware

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// =============================================================================
// Request ID Middleware
// =============================================================================

const (
	// RequestIDHeader is the header name for request ID
	RequestIDHeader = "X-Request-ID"
	// RequestIDKey is the context key for request ID
	RequestIDKey = "request_id"
)

// RequestID returns a middleware that generates or extracts request IDs
func RequestID() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Try to get request ID from header
			requestID := c.Request().Header.Get(RequestIDHeader)

			// Generate new if not provided
			if requestID == "" {
				requestID = uuid.New().String()
			}

			// Set in response header
			c.Response().Header().Set(RequestIDHeader, requestID)

			// Store in context
			c.Set(RequestIDKey, requestID)

			return next(c)
		}
	}
}

// GetRequestID extracts request ID from context
func GetRequestID(c echo.Context) string {
	if id, ok := c.Get(RequestIDKey).(string); ok {
		return id
	}
	return ""
}
