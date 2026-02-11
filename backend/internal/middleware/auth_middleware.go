// Package middleware contains HTTP middleware.
package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/hirokikayanuma/timecard-system/backend/internal/domain"
	"github.com/hirokikayanuma/timecard-system/backend/internal/service"
)

// ContextKey is a type for context keys.
type ContextKey string

const (
	// UserContextKey is the context key for the current user.
	UserContextKey ContextKey = "user"
	// SessionIDContextKey is the context key for the session ID.
	SessionIDContextKey ContextKey = "session_id"
)

// SessionCookieName is the name of the session cookie.
const SessionCookieName = "session_id"

// AuthMiddleware provides authentication middleware.
type AuthMiddleware struct {
	authService *service.AuthService
}

// NewAuthMiddleware creates a new AuthMiddleware.
func NewAuthMiddleware(authService *service.AuthService) *AuthMiddleware {
	return &AuthMiddleware{authService: authService}
}

// Authenticate validates the session and adds user to context.
func (m *AuthMiddleware) Authenticate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Get session ID from cookie
		cookie, err := c.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"error": "Authentication required",
				"code":  "UNAUTHORIZED",
			})
		}

		sessionID := cookie.Value

		// Validate session
		user, err := m.authService.ValidateSession(c.Request().Context(), sessionID)
		if err != nil {
			// Clear invalid cookie
			clearSessionCookie(c)
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"error": "Session expired or invalid",
				"code":  "UNAUTHORIZED",
			})
		}

		// Refresh session on each request
		_ = m.authService.RefreshSession(c.Request().Context(), sessionID)

		// Store user and session ID in context
		c.Set(string(UserContextKey), user)
		c.Set(string(SessionIDContextKey), sessionID)

		return next(c)
	}
}

// RequireAdmin requires admin role.
func (m *AuthMiddleware) RequireAdmin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		user := GetUserFromContext(c)
		if user == nil {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"error": "Authentication required",
				"code":  "UNAUTHORIZED",
			})
		}

		if !user.IsAdmin() {
			return c.JSON(http.StatusForbidden, map[string]interface{}{
				"error": "Admin access required",
				"code":  "FORBIDDEN",
			})
		}

		return next(c)
	}
}

// GetUserFromContext retrieves the current user from context.
func GetUserFromContext(c echo.Context) *domain.User {
	user, ok := c.Get(string(UserContextKey)).(*domain.User)
	if !ok {
		return nil
	}
	return user
}

// GetSessionIDFromContext retrieves the session ID from context.
func GetSessionIDFromContext(c echo.Context) string {
	sessionID, ok := c.Get(string(SessionIDContextKey)).(string)
	if !ok {
		return ""
	}
	return sessionID
}

// SetSessionCookie sets the session cookie.
func SetSessionCookie(c echo.Context, sessionID string, maxAge int) {
	cookie := &http.Cookie{
		Name:     SessionCookieName,
		Value:    sessionID,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   !strings.HasPrefix(c.Request().Host, "localhost"),
		SameSite: http.SameSiteLaxMode,
	}
	c.SetCookie(cookie)
}

// clearSessionCookie clears the session cookie.
func clearSessionCookie(c echo.Context) {
	cookie := &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	}
	c.SetCookie(cookie)
}
