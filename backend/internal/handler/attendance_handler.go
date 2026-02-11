package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/hirokikayanuma/timecard-system/backend/internal/domain"
	"github.com/hirokikayanuma/timecard-system/backend/internal/service"
	"github.com/labstack/echo/v4"
)

// =============================================================================
// Attendance Handler
// =============================================================================

// AttendanceHandler handles attendance-related HTTP requests
type AttendanceHandler struct {
	attendanceService service.AttendanceService
}

// NewAttendanceHandler creates a new AttendanceHandler
func NewAttendanceHandler(attendanceService service.AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{
		attendanceService: attendanceService,
	}
}

// =============================================================================
// Response Types
// =============================================================================

// ClockInResponse represents the response for clock-in
type ClockInResponse struct {
	Message    string             `json:"message"`
	Attendance *domain.Attendance `json:"attendance"`
}

// ClockOutResponse represents the response for clock-out
type ClockOutResponse struct {
	Message    string             `json:"message"`
	Attendance *domain.Attendance `json:"attendance"`
}

// TodayStatusResponse represents the response for today's attendance status
type TodayStatusResponse struct {
	Status     domain.AttendanceStatus `json:"status"`
	Attendance *domain.Attendance      `json:"attendance,omitempty"`
}

// =============================================================================
// Route Registration
// =============================================================================

// Register registers the attendance routes
func (h *AttendanceHandler) Register(g *echo.Group) {
	g.POST("/clock-in", h.ClockIn)
	g.POST("/clock-out", h.ClockOut)
	g.GET("/today", h.GetToday)
	g.GET("/history", h.GetHistory)
}

// =============================================================================
// Handlers
// =============================================================================

// ClockIn handles POST /attendance/clock-in
// Records a clock-in for the authenticated user
func (h *AttendanceHandler) ClockIn(c echo.Context) error {
	// Get user from context (set by auth middleware)
	user, ok := c.Get("user").(*domain.User)
	if !ok || user == nil {
		return UnauthorizedError(c, "認証が必要です")
	}

	// Call service to clock in
	attendance, err := h.attendanceService.ClockIn(c.Request().Context(), user.ID)
	if err != nil {
		// Handle specific errors
		if errors.Is(err, service.ErrAlreadyClockedIn) {
			return c.JSON(http.StatusConflict, NewErrorResponse(ErrCodeAlreadyClockedIn, err.Error()))
		}
		return InternalError(c, "出勤処理に失敗しました")
	}

	return c.JSON(http.StatusOK, ClockInResponse{
		Message:    "出勤しました",
		Attendance: attendance,
	})
}

// ClockOut handles POST /attendance/clock-out
// Records a clock-out for the authenticated user
func (h *AttendanceHandler) ClockOut(c echo.Context) error {
	// Get user from context (set by auth middleware)
	user, ok := c.Get("user").(*domain.User)
	if !ok || user == nil {
		return UnauthorizedError(c, "認証が必要です")
	}

	// Call service to clock out
	attendance, err := h.attendanceService.ClockOut(c.Request().Context(), user.ID)
	if err != nil {
		// Handle specific errors
		if errors.Is(err, service.ErrNotClockedIn) {
			return c.JSON(http.StatusBadRequest, NewErrorResponse(ErrCodeNotClockedIn, err.Error()))
		}
		if errors.Is(err, service.ErrAlreadyClockedOut) {
			return c.JSON(http.StatusConflict, NewErrorResponse(ErrCodeAlreadyClockedOut, err.Error()))
		}
		return InternalError(c, "退勤処理に失敗しました")
	}

	return c.JSON(http.StatusOK, ClockOutResponse{
		Message:    "退勤しました",
		Attendance: attendance,
	})
}

// GetToday handles GET /attendance/today
// Returns the current attendance status for the authenticated user
func (h *AttendanceHandler) GetToday(c echo.Context) error {
	// Get user from context (set by auth middleware)
	user, ok := c.Get("user").(*domain.User)
	if !ok || user == nil {
		return UnauthorizedError(c, "認証が必要です")
	}

	// Call service to get today's status
	status, err := h.attendanceService.GetTodayStatus(c.Request().Context(), user.ID)
	if err != nil {
		return InternalError(c, "ステータス取得に失敗しました")
	}

	return c.JSON(http.StatusOK, TodayStatusResponse{
		Status:     status.Status,
		Attendance: status.Attendance,
	})
}

// =============================================================================
// History Response Types
// =============================================================================

// HistoryResponse represents the response for attendance history
type HistoryResponse struct {
	Attendances []domain.Attendance `json:"attendances"`
	Total       int                 `json:"total"`
	Page        int                 `json:"page"`
	Limit       int                 `json:"limit"`
}

// GetHistory handles GET /attendance/history
// Returns the attendance history for the authenticated user
func (h *AttendanceHandler) GetHistory(c echo.Context) error {
	// Get user from context (set by auth middleware)
	user, ok := c.Get("user").(*domain.User)
	if !ok || user == nil {
		return UnauthorizedError(c, "認証が必要です")
	}

	// Parse query parameters
	startDateStr := c.QueryParam("start_date")
	endDateStr := c.QueryParam("end_date")
	pageStr := c.QueryParam("page")
	limitStr := c.QueryParam("limit")

	// Default values
	page := 1
	limit := 20

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	// Parse dates (default to current month)
	var startDate, endDate time.Time
	now := time.Now()

	if startDateStr != "" {
		if t, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = t
		} else {
			return BadRequestError(c, "start_dateの形式が不正です (YYYY-MM-DD)")
		}
	} else {
		// Default to first day of current month
		startDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	}

	if endDateStr != "" {
		if t, err := time.Parse("2006-01-02", endDateStr); err == nil {
			// End date should be inclusive, so add 1 day
			endDate = t.AddDate(0, 0, 1)
		} else {
			return BadRequestError(c, "end_dateの形式が不正です (YYYY-MM-DD)")
		}
	} else {
		// Default to last day of current month
		endDate = time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location())
	}

	// Get history from service
	attendances, err := h.attendanceService.GetAttendanceHistory(c.Request().Context(), user.ID, startDate, endDate)
	if err != nil {
		return InternalError(c, "履歴の取得に失敗しました")
	}

	// Apply pagination
	total := len(attendances)
	offset := (page - 1) * limit
	end := offset + limit
	if offset > total {
		offset = total
	}
	if end > total {
		end = total
	}

	paginatedAttendances := attendances[offset:end]

	return c.JSON(http.StatusOK, HistoryResponse{
		Attendances: paginatedAttendances,
		Total:       total,
		Page:        page,
		Limit:       limit,
	})
}
