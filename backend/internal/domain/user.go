// Package domain contains the core business entities.
package domain

import (
	"time"
)

// Role represents user role type.
type Role string

const (
	// RoleEmployee is the default role for regular employees.
	RoleEmployee Role = "employee"
	// RoleAdmin is the role for administrators.
	RoleAdmin Role = "admin"
)

// User represents a system user (employee or admin).
type User struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Email        string    `gorm:"column:email;type:varchar(255);uniqueIndex:idx_users_email;not null" json:"email"`
	PasswordHash string    `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
	Name         string    `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Role         Role      `gorm:"column:role;type:varchar(20);not null;default:'employee'" json:"role"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`

	// Associations
	Attendances []Attendance `gorm:"foreignKey:UserID" json:"attendances,omitempty"`
}

// TableName specifies the table name for User.
func (User) TableName() string {
	return "users"
}

// IsAdmin checks if the user has admin role.
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// IsEmployee checks if the user has employee role.
func (u *User) IsEmployee() bool {
	return u.Role == RoleEmployee
}
