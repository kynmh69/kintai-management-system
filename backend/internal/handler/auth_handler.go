// Package handler contains HTTP handlers.
package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/hirokikayanuma/timecard-system/backend/internal/middleware"
	"github.com/hirokikayanuma/timecard-system/backend/internal/service"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	authService   *service.AuthService
	cookieMaxAge  int // in seconds
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authService *service.AuthService, cookieMaxAge int) *AuthHandler {
	return &AuthHandler{
		authService:  authService,
		cookieMaxAge: cookieMaxAge,
	}
}

// LoginRequest represents a login request.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

// LoginResponse represents a login response.
type LoginResponse struct {
	User    UserResponse `json:"user"`
	Message string       `json:"message"`
}

// UserResponse represents user data in responses.
type UserResponse struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

// Login handles POST /auth/login.
func (h *AuthHandler) Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return BadRequestError(c, "Invalid request body")
	}

	// Validate
	if req.Email == "" || req.Password == "" {
		return ValidationError(c, "Email and password are required", nil)
	}

	// Authenticate
	result, err := h.authService.Login(c.Request().Context(), service.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return UnauthorizedError(c, "Invalid email or password")
	}

	// Set session cookie
	middleware.SetSessionCookie(c, result.SessionID, h.cookieMaxAge)

	return c.JSON(http.StatusOK, LoginResponse{
		User: UserResponse{
			ID:        result.User.ID,
			Email:     result.User.Email,
			Name:      result.User.Name,
			Role:      string(result.User.Role),
			CreatedAt: result.User.CreatedAt.Format("2006-01-02T15:04:05Z"),
		},
		Message: "Login successful",
	})
}

// Logout handles POST /auth/logout.
func (h *AuthHandler) Logout(c echo.Context) error {
	sessionID := middleware.GetSessionIDFromContext(c)
	if sessionID != "" {
		_ = h.authService.Logout(c.Request().Context(), sessionID)
	}

	// Clear cookie
	middleware.SetSessionCookie(c, "", -1)

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Logged out successfully",
	})
}

// Me handles GET /auth/me.
func (h *AuthHandler) Me(c echo.Context) error {
	user := middleware.GetUserFromContext(c)
	if user == nil {
		return UnauthorizedError(c, "Not authenticated")
	}

	return c.JSON(http.StatusOK, UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

// Register adds auth routes to the router.
func (h *AuthHandler) Register(g *echo.Group, authMiddleware *middleware.AuthMiddleware) {
	g.POST("/login", h.Login)
	g.POST("/logout", h.Logout, authMiddleware.Authenticate)
	g.GET("/me", h.Me, authMiddleware.Authenticate)
}
