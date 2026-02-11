// Package repository provides data access layer interfaces and implementations.
package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/hirokikayanuma/timecard-system/backend/internal/domain"
)

// ErrUserNotFound is returned when a user is not found.
var ErrUserNotFound = errors.New("user not found")

// ErrDuplicateEmail is returned when email already exists.
var ErrDuplicateEmail = errors.New("email already exists")

// UserRepository handles user data access.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// FindByID finds a user by ID.
func (r *UserRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	var user domain.User
	result := r.db.WithContext(ctx).First(&user, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, result.Error
	}
	return &user, nil
}

// FindByEmail finds a user by email.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	result := r.db.WithContext(ctx).Where("email = ?", email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, result.Error
	}
	return &user, nil
}

// Create creates a new user.
func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	// Check for duplicate email
	var count int64
	r.db.WithContext(ctx).Model(&domain.User{}).Where("email = ?", user.Email).Count(&count)
	if count > 0 {
		return ErrDuplicateEmail
	}

	result := r.db.WithContext(ctx).Create(user)
	return result.Error
}

// Update updates a user.
func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	result := r.db.WithContext(ctx).Save(user)
	return result.Error
}

// List returns all users with pagination.
func (r *UserRepository) List(ctx context.Context, page, limit int) ([]domain.User, int64, error) {
	var users []domain.User
	var total int64

	// Count total
	r.db.WithContext(ctx).Model(&domain.User{}).Count(&total)

	// Get paginated results
	offset := (page - 1) * limit
	result := r.db.WithContext(ctx).
		Order("id ASC").
		Offset(offset).
		Limit(limit).
		Find(&users)

	if result.Error != nil {
		return nil, 0, result.Error
	}

	return users, total, nil
}

// ListEmployees returns all users with employee role with pagination.
func (r *UserRepository) ListEmployees(ctx context.Context, page, limit int) ([]domain.User, int64, error) {
	var users []domain.User
	var total int64

	// Count total
	r.db.WithContext(ctx).Model(&domain.User{}).Where("role = ?", domain.RoleEmployee).Count(&total)

	// Get paginated results
	offset := (page - 1) * limit
	result := r.db.WithContext(ctx).
		Where("role = ?", domain.RoleEmployee).
		Order("id ASC").
		Offset(offset).
		Limit(limit).
		Find(&users)

	if result.Error != nil {
		return nil, 0, result.Error
	}

	return users, total, nil
}
