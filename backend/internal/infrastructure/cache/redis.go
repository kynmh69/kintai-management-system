// Package cache provides Redis connection management.
package cache

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/hirokikayanuma/timecard-system/backend/internal/config"
)

// NewConnection creates a new Redis connection.
func NewConnection(cfg *config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Println("Connected to Redis")
	return client, nil
}

// Close closes the Redis connection.
func Close(client *redis.Client) error {
	return client.Close()
}

// SessionStore provides session management functionality.
type SessionStore struct {
	client   *redis.Client
	duration time.Duration
}

// NewSessionStore creates a new session store.
func NewSessionStore(client *redis.Client, duration time.Duration) *SessionStore {
	return &SessionStore{
		client:   client,
		duration: duration,
	}
}

// Set stores a session value.
func (s *SessionStore) Set(ctx context.Context, key string, value interface{}) error {
	return s.client.Set(ctx, key, value, s.duration).Err()
}

// Get retrieves a session value.
func (s *SessionStore) Get(ctx context.Context, key string) (string, error) {
	return s.client.Get(ctx, key).Result()
}

// Delete removes a session.
func (s *SessionStore) Delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, key).Err()
}

// Exists checks if a session exists.
func (s *SessionStore) Exists(ctx context.Context, key string) (bool, error) {
	result, err := s.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}
