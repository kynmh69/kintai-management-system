// Package cache provides session management using Redis.
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Session errors.
var (
	ErrSessionNotFound = errors.New("session not found")
	ErrSessionExpired  = errors.New("session expired")
)

// Session represents a user session.
type Session struct {
	UserID    int64     `json:"user_id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// SessionManager handles session operations.
type SessionManager struct {
	client   *redis.Client
	duration time.Duration
	prefix   string
}

// NewSessionManager creates a new session manager.
func NewSessionManager(client *redis.Client, duration time.Duration) *SessionManager {
	return &SessionManager{
		client:   client,
		duration: duration,
		prefix:   "session:",
	}
}

// Create creates a new session and returns the session ID.
func (m *SessionManager) Create(ctx context.Context, userID int64, email, role string) (string, error) {
	// Generate session ID
	sessionID := generateSessionID()

	session := Session{
		UserID:    userID,
		Email:     email,
		Role:      role,
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(m.duration),
	}

	// Serialize session
	data, err := json.Marshal(session)
	if err != nil {
		return "", fmt.Errorf("failed to marshal session: %w", err)
	}

	// Store in Redis
	key := m.prefix + sessionID
	if err := m.client.Set(ctx, key, data, m.duration).Err(); err != nil {
		return "", fmt.Errorf("failed to store session: %w", err)
	}

	return sessionID, nil
}

// Get retrieves a session by ID.
func (m *SessionManager) Get(ctx context.Context, sessionID string) (*Session, error) {
	key := m.prefix + sessionID
	data, err := m.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrSessionNotFound
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	var session Session
	if err := json.Unmarshal([]byte(data), &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	// Check if expired
	if time.Now().UTC().After(session.ExpiresAt) {
		// Delete expired session
		_ = m.Delete(ctx, sessionID)
		return nil, ErrSessionExpired
	}

	return &session, nil
}

// Delete removes a session.
func (m *SessionManager) Delete(ctx context.Context, sessionID string) error {
	key := m.prefix + sessionID
	return m.client.Del(ctx, key).Err()
}

// Refresh extends the session expiration.
func (m *SessionManager) Refresh(ctx context.Context, sessionID string) error {
	key := m.prefix + sessionID

	// Get current session
	session, err := m.Get(ctx, sessionID)
	if err != nil {
		return err
	}

	// Update expiration
	session.ExpiresAt = time.Now().UTC().Add(m.duration)

	// Serialize and store
	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	return m.client.Set(ctx, key, data, m.duration).Err()
}

// generateSessionID generates a random session ID.
func generateSessionID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), time.Now().Unix())
}
