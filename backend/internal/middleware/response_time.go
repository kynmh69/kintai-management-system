package middleware

import (
	"time"

	"github.com/hirokikayanuma/timecard-system/backend/internal/infrastructure/logger"
	"github.com/labstack/echo/v4"
)

// =============================================================================
// Response Time Monitoring Middleware
// =============================================================================

const (
	// ResponseTimeHeader is the header name for response time
	ResponseTimeHeader = "X-Response-Time"
)

// ResponseTimeConfig holds configuration for response time middleware
type ResponseTimeConfig struct {
	// LogSlowRequests enables logging for requests exceeding SlowThreshold
	LogSlowRequests bool
	// SlowThreshold is the duration above which requests are considered slow
	SlowThreshold time.Duration
}

// DefaultResponseTimeConfig returns default configuration
func DefaultResponseTimeConfig() ResponseTimeConfig {
	return ResponseTimeConfig{
		LogSlowRequests: true,
		SlowThreshold:   500 * time.Millisecond,
	}
}

// ResponseTime returns middleware that measures and logs response time
func ResponseTime(cfg ResponseTimeConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// Call next handler
			err := next(c)

			// Calculate duration
			duration := time.Since(start)

			// Set response header
			c.Response().Header().Set(ResponseTimeHeader, duration.String())

			// Log request with timing
			req := c.Request()
			res := c.Response()

			logEvent := logger.Info().
				Str("method", req.Method).
				Str("path", req.URL.Path).
				Int("status", res.Status).
				Dur("duration", duration).
				Str("request_id", GetRequestID(c))

			// Log as warning if slow
			if cfg.LogSlowRequests && duration > cfg.SlowThreshold {
				logEvent = logger.Warn().
					Str("method", req.Method).
					Str("path", req.URL.Path).
					Int("status", res.Status).
					Dur("duration", duration).
					Str("request_id", GetRequestID(c)).
					Bool("slow_request", true)
			}

			if err != nil {
				logEvent.Err(err).Msg("Request completed with error")
			} else {
				logEvent.Msg("Request completed")
			}

			return err
		}
	}
}

// DefaultResponseTime returns response time middleware with default configuration
func DefaultResponseTime() echo.MiddlewareFunc {
	return ResponseTime(DefaultResponseTimeConfig())
}
