package repository

import (
	"context"
	"time"

	"github.com/hirokikayanuma/timecard-system/backend/internal/domain"
	"gorm.io/gorm"
)

// =============================================================================
// Attendance Repository Interface
// =============================================================================

// AttendanceRepository defines the interface for attendance data access
type AttendanceRepository interface {
	// Create creates a new attendance record
	Create(ctx context.Context, attendance *domain.Attendance) error
	// FindByID finds an attendance record by ID
	FindByID(ctx context.Context, id int64) (*domain.Attendance, error)
	// FindLatestByUserAndDate finds the latest attendance record for a user on a specific date
	FindLatestByUserAndDate(ctx context.Context, userID int64, date time.Time) (*domain.Attendance, error)
	// Update updates an existing attendance record
	Update(ctx context.Context, attendance *domain.Attendance) error
	// FindByUserAndDateRange finds all attendance records for a user within a date range
	FindByUserAndDateRange(ctx context.Context, userID int64, startDate, endDate time.Time) ([]domain.Attendance, error)
	// FindAllByDateRange finds all attendance records within a date range (admin use)
	FindAllByDateRange(ctx context.Context, startDate, endDate time.Time) ([]domain.Attendance, error)
}

// =============================================================================
// Attendance Repository Implementation
// =============================================================================

type attendanceRepository struct {
	db *gorm.DB
}

// NewAttendanceRepository creates a new AttendanceRepository
func NewAttendanceRepository(db *gorm.DB) AttendanceRepository {
	return &attendanceRepository{db: db}
}

// Create creates a new attendance record
func (r *attendanceRepository) Create(ctx context.Context, attendance *domain.Attendance) error {
	return r.db.WithContext(ctx).Create(attendance).Error
}

// FindByID finds an attendance record by ID
func (r *attendanceRepository) FindByID(ctx context.Context, id int64) (*domain.Attendance, error) {
	var attendance domain.Attendance
	err := r.db.WithContext(ctx).First(&attendance, id).Error
	if err != nil {
		return nil, err
	}
	return &attendance, nil
}

// FindLatestByUserAndDate finds the latest attendance record for a user on a specific date
func (r *attendanceRepository) FindLatestByUserAndDate(ctx context.Context, userID int64, date time.Time) (*domain.Attendance, error) {
	var attendance domain.Attendance

	// Get the start and end of the day in local time
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Where("clock_in_at >= ?", startOfDay).
		Where("clock_in_at < ?", endOfDay).
		Order("clock_in_at DESC").
		First(&attendance).Error

	if err != nil {
		return nil, err
	}
	return &attendance, nil
}

// Update updates an existing attendance record
func (r *attendanceRepository) Update(ctx context.Context, attendance *domain.Attendance) error {
	return r.db.WithContext(ctx).Save(attendance).Error
}

// FindByUserAndDateRange finds all attendance records for a user within a date range
func (r *attendanceRepository) FindByUserAndDateRange(ctx context.Context, userID int64, startDate, endDate time.Time) ([]domain.Attendance, error) {
	var attendances []domain.Attendance

	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Where("clock_in_at >= ?", startDate).
		Where("clock_in_at < ?", endDate).
		Order("clock_in_at DESC").
		Find(&attendances).Error

	if err != nil {
		return nil, err
	}
	return attendances, nil
}

// FindAllByDateRange finds all attendance records within a date range (admin use)
func (r *attendanceRepository) FindAllByDateRange(ctx context.Context, startDate, endDate time.Time) ([]domain.Attendance, error) {
	var attendances []domain.Attendance

	err := r.db.WithContext(ctx).
		Preload("User").
		Where("clock_in_at >= ?", startDate).
		Where("clock_in_at < ?", endDate).
		Order("clock_in_at DESC").
		Find(&attendances).Error

	if err != nil {
		return nil, err
	}
	return attendances, nil
}
