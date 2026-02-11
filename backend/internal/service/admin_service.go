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
// Admin Service Errors
// =============================================================================

var (
	// ErrEmailAlreadyExists is returned when the email is already registered
	ErrEmailAlreadyExists = errors.New("このメールアドレスは既に登録されています")
)

// =============================================================================
// Admin Service Types
// =============================================================================

// EmployeeAttendanceSummary represents attendance summary for an employee
type EmployeeAttendanceSummary struct {
	UserID     int64   `json:"user_id"`
	UserName   string  `json:"user_name"`
	TotalDays  int     `json:"total_days"`
	TotalHours float64 `json:"total_hours"`
}

// AttendanceReport represents the attendance report for a period
type AttendanceReport struct {
	Summaries []EmployeeAttendanceSummary `json:"summaries"`
	Period    struct {
		StartDate string `json:"start_date"`
		EndDate   string `json:"end_date"`
	} `json:"period"`
}

// =============================================================================
// Admin Service Interface
// =============================================================================

// AdminService defines the interface for admin business logic
type AdminService interface {
	// CreateEmployee creates a new employee account
	CreateEmployee(ctx context.Context, email, password, name string) (*domain.User, error)
	// ListEmployees returns a list of employees with pagination
	ListEmployees(ctx context.Context, page, limit int) ([]domain.User, int64, error)
	// GetEmployee returns a single employee by ID
	GetEmployee(ctx context.Context, id int64) (*domain.User, error)
	// GetAttendanceReport returns attendance report for all employees in a period
	GetAttendanceReport(ctx context.Context, startDate, endDate time.Time) (*AttendanceReport, error)
}

// =============================================================================
// Admin Service Implementation
// =============================================================================

type adminService struct {
	userRepo       *repository.UserRepository
	attendanceRepo repository.AttendanceRepository
}

// NewAdminService creates a new AdminService
func NewAdminService(userRepo *repository.UserRepository, attendanceRepo repository.AttendanceRepository) AdminService {
	return &adminService{
		userRepo:       userRepo,
		attendanceRepo: attendanceRepo,
	}
}

// CreateEmployee creates a new employee account
func (s *adminService) CreateEmployee(ctx context.Context, email, password, name string) (*domain.User, error) {
	// Check if email already exists
	existingUser, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	// Hash password
	hashedPassword, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	// Create employee
	user := &domain.User{
		Email:        email,
		PasswordHash: hashedPassword,
		Name:         name,
		Role:         domain.RoleEmployee,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// ListEmployees returns a list of employees with pagination
func (s *adminService) ListEmployees(ctx context.Context, page, limit int) ([]domain.User, int64, error) {
	offset := (page - 1) * limit
	return s.userRepo.ListEmployees(ctx, limit, offset)
}

// GetEmployee returns a single employee by ID
func (s *adminService) GetEmployee(ctx context.Context, id int64) (*domain.User, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !user.IsEmployee() {
		return nil, gorm.ErrRecordNotFound
	}
	return user, nil
}

// GetAttendanceReport returns attendance report for all employees in a period
func (s *adminService) GetAttendanceReport(ctx context.Context, startDate, endDate time.Time) (*AttendanceReport, error) {
	// Get all employees
	employees, _, err := s.userRepo.ListEmployees(ctx, 1000, 0)
	if err != nil {
		return nil, err
	}

	// Get all attendances for the period
	attendances, err := s.attendanceRepo.FindAllByDateRange(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Build a map of user ID to user name
	userNames := make(map[int64]string)
	for _, emp := range employees {
		userNames[emp.ID] = emp.Name
	}

	// Group attendances by user and calculate summaries
	userStats := make(map[int64]struct {
		totalDays    int
		totalMinutes float64
	})

	for _, att := range attendances {
		stats := userStats[att.UserID]
		stats.totalDays++
		if att.ClockOutAt != nil {
			duration := att.ClockOutAt.Sub(att.ClockInAt)
			stats.totalMinutes += duration.Minutes()
		}
		userStats[att.UserID] = stats
	}

	// Build summaries
	var summaries []EmployeeAttendanceSummary
	for _, emp := range employees {
		stats, exists := userStats[emp.ID]
		summary := EmployeeAttendanceSummary{
			UserID:   emp.ID,
			UserName: emp.Name,
		}
		if exists {
			summary.TotalDays = stats.totalDays
			summary.TotalHours = stats.totalMinutes / 60.0
		}
		summaries = append(summaries, summary)
	}

	report := &AttendanceReport{
		Summaries: summaries,
	}
	report.Period.StartDate = startDate.Format("2006-01-02")
	report.Period.EndDate = endDate.Format("2006-01-02")

	return report, nil
}
