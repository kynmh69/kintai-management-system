package service

import (
	"context"
	"errors"
	"time"

	"github.com/hirokikayanuma/timecard-system/backend/internal/domain"
	"github.com/hirokikayanuma/timecard-system/backend/internal/repository"
	"gorm.io/gorm"
)

// =============================================================================
// Attendance Service Errors
// =============================================================================

var (
	// ErrAlreadyClockedIn is returned when user tries to clock in while already working
	ErrAlreadyClockedIn = errors.New("既に出勤済みです")
	// ErrNotClockedIn is returned when user tries to clock out without being clocked in
	ErrNotClockedIn = errors.New("出勤していません")
	// ErrAlreadyClockedOut is returned when user tries to clock out while already finished
	ErrAlreadyClockedOut = errors.New("既に退勤済みです")
)

// =============================================================================
// Attendance Service Interface
// =============================================================================

// AttendanceService defines the interface for attendance business logic
type AttendanceService interface {
	// ClockIn records a clock-in for the user (with duplicate prevention)
	ClockIn(ctx context.Context, userID int64) (*domain.Attendance, error)
	// ClockOut records a clock-out for the user (with validation)
	ClockOut(ctx context.Context, userID int64) (*domain.Attendance, error)
	// GetTodayStatus returns the current attendance status for the user today
	GetTodayStatus(ctx context.Context, userID int64) (*domain.TodayAttendance, error)
	// GetAttendanceHistory returns attendance records for a user within a date range
	GetAttendanceHistory(ctx context.Context, userID int64, startDate, endDate time.Time) ([]domain.Attendance, error)
}

// =============================================================================
// Attendance Service Implementation
// =============================================================================

type attendanceService struct {
	attendanceRepo repository.AttendanceRepository
}

// NewAttendanceService creates a new AttendanceService
func NewAttendanceService(attendanceRepo repository.AttendanceRepository) AttendanceService {
	return &attendanceService{
		attendanceRepo: attendanceRepo,
	}
}

// ClockIn records a clock-in for the user
// Business rules:
// - If user has not clocked in today, create a new attendance record
// - If user is already WORKING, return ErrAlreadyClockedIn
// - If user has FINISHED today, create a new attendance record (re-clock-in allowed)
func (s *attendanceService) ClockIn(ctx context.Context, userID int64) (*domain.Attendance, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Find the latest attendance record for today
	latest, err := s.attendanceRepo.FindLatestByUserAndDate(ctx, userID, today)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// If there's a record and user is still working, prevent double clock-in
	if latest != nil && latest.IsWorking() {
		return nil, ErrAlreadyClockedIn
	}

	// Create a new attendance record
	// This handles both:
	// - First clock-in of the day (no previous record)
	// - Re-clock-in after clock-out (previous record with FINISHED status)
	attendance := &domain.Attendance{
		UserID:    userID,
		WorkDate:  today,
		ClockInAt: now,
	}

	if err := s.attendanceRepo.Create(ctx, attendance); err != nil {
		return nil, err
	}

	return attendance, nil
}

// ClockOut records a clock-out for the user
// Business rules:
// - If user is WORKING, record the clock-out time
// - If user is NOT_WORKING (no clock-in today), return ErrNotClockedIn
// - If user is FINISHED, return ErrAlreadyClockedOut
func (s *attendanceService) ClockOut(ctx context.Context, userID int64) (*domain.Attendance, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Find the latest attendance record for today
	latest, err := s.attendanceRepo.FindLatestByUserAndDate(ctx, userID, today)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotClockedIn
		}
		return nil, err
	}

	// Check the current status
	if latest.IsFinished() {
		return nil, ErrAlreadyClockedOut
	}

	if !latest.IsWorking() {
		return nil, ErrNotClockedIn
	}

	// Record the clock-out time
	latest.ClockOutAt = &now

	if err := s.attendanceRepo.Update(ctx, latest); err != nil {
		return nil, err
	}

	return latest, nil
}

// GetTodayStatus returns the current attendance status for the user today
func (s *attendanceService) GetTodayStatus(ctx context.Context, userID int64) (*domain.TodayAttendance, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Find the latest attendance record for today
	latest, err := s.attendanceRepo.FindLatestByUserAndDate(ctx, userID, today)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// No record today = not working
			result := domain.TodayAttendance{
				Status:     domain.StatusNotWorking,
				Attendance: nil,
			}
			return &result, nil
		}
		return nil, err
	}

	// Determine status based on attendance record
	var status domain.AttendanceStatus
	if latest.IsWorking() {
		status = domain.StatusWorking
	} else {
		status = domain.StatusFinished
	}

	result := domain.TodayAttendance{
		Status:     status,
		Attendance: latest,
	}
	return &result, nil
}

// GetAttendanceHistory returns attendance records for a user within a date range
func (s *attendanceService) GetAttendanceHistory(ctx context.Context, userID int64, startDate, endDate time.Time) ([]domain.Attendance, error) {
	return s.attendanceRepo.FindByUserAndDateRange(ctx, userID, startDate, endDate)
}
