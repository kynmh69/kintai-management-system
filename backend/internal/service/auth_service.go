// Package service contains business logic layer.
package service

import (
	"context"
	"errors"

	"github.com/hirokikayanuma/timecard-system/backend/internal/domain"
	"github.com/hirokikayanuma/timecard-system/backend/internal/infrastructure/cache"
	"github.com/hirokikayanuma/timecard-system/backend/internal/repository"
)

// Auth errors.
var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrSessionInvalid     = errors.New("session is invalid")
)

// AuthService handles authentication logic.
type AuthService struct {
	userRepo       *repository.UserRepository
	sessionManager *cache.SessionManager
}

// NewAuthService creates a new AuthService.
func NewAuthService(userRepo *repository.UserRepository, sessionManager *cache.SessionManager) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		sessionManager: sessionManager,
	}
}

// LoginInput represents login request data.
type LoginInput struct {
	Email    string
	Password string
}

// LoginResult represents login response data.
type LoginResult struct {
	User      *domain.User
	SessionID string
}

// Login authenticates a user and creates a session.
func (s *AuthService) Login(ctx context.Context, input LoginInput) (*LoginResult, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// Check password
	if err := CheckPassword(input.Password, user.PasswordHash); err != nil {
		if errors.Is(err, ErrInvalidPassword) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// Create session
	sessionID, err := s.sessionManager.Create(ctx, user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		User:      user,
		SessionID: sessionID,
	}, nil
}

// Logout destroys a session.
func (s *AuthService) Logout(ctx context.Context, sessionID string) error {
	return s.sessionManager.Delete(ctx, sessionID)
}

// ValidateSession validates a session and returns the associated user.
func (s *AuthService) ValidateSession(ctx context.Context, sessionID string) (*domain.User, error) {
	// Get session
	session, err := s.sessionManager.Get(ctx, sessionID)
	if err != nil {
		if errors.Is(err, cache.ErrSessionNotFound) || errors.Is(err, cache.ErrSessionExpired) {
			return nil, ErrSessionInvalid
		}
		return nil, err
	}

	// Find user
	user, err := s.userRepo.FindByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			// User deleted, invalidate session
			_ = s.sessionManager.Delete(ctx, sessionID)
			return nil, ErrSessionInvalid
		}
		return nil, err
	}

	return user, nil
}

// RefreshSession extends the session expiration.
func (s *AuthService) RefreshSession(ctx context.Context, sessionID string) error {
	return s.sessionManager.Refresh(ctx, sessionID)
}

// GetCurrentUser returns the user from session.
func (s *AuthService) GetCurrentUser(ctx context.Context, sessionID string) (*domain.User, error) {
	return s.ValidateSession(ctx, sessionID)
}
