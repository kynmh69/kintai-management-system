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
// Admin Handler
// =============================================================================

// AdminHandler handles admin-related HTTP requests
type AdminHandler struct {
	adminService service.AdminService
}

// NewAdminHandler creates a new AdminHandler
func NewAdminHandler(adminService service.AdminService) *AdminHandler {
	return &AdminHandler{
		adminService: adminService,
	}
}

// =============================================================================
// Request/Response Types
// =============================================================================

// CreateEmployeeRequest represents the request body for creating an employee
type CreateEmployeeRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name" validate:"required"`
}

// CreateEmployeeResponse represents the response for creating an employee
type CreateEmployeeResponse struct {
	Employee *domain.User `json:"employee"`
	Message  string       `json:"message"`
}

// EmployeeListResponse represents the response for listing employees
type EmployeeListResponse struct {
	Employees []domain.User `json:"employees"`
	Total     int64         `json:"total"`
	Page      int           `json:"page"`
	Limit     int           `json:"limit"`
}

// =============================================================================
// Route Registration
// =============================================================================

// Register registers the admin routes
func (h *AdminHandler) Register(g *echo.Group) {
	g.GET("/employees", h.ListEmployees)
	g.POST("/employees", h.CreateEmployee)
	g.GET("/employees/:id", h.GetEmployee)
	g.GET("/reports", h.GetReports)
}

// =============================================================================
// Handlers
// =============================================================================

// ListEmployees handles GET /admin/employees
// Returns a paginated list of employees
func (h *AdminHandler) ListEmployees(c echo.Context) error {
	// Parse pagination params
	page := 1
	limit := 20

	if pageStr := c.QueryParam("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if limitStr := c.QueryParam("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	employees, total, err := h.adminService.ListEmployees(c.Request().Context(), page, limit)
	if err != nil {
		return InternalError(c, "従業員一覧の取得に失敗しました")
	}

	return c.JSON(http.StatusOK, EmployeeListResponse{
		Employees: employees,
		Total:     total,
		Page:      page,
		Limit:     limit,
	})
}

// CreateEmployee handles POST /admin/employees
// Creates a new employee account
func (h *AdminHandler) CreateEmployee(c echo.Context) error {
	var req CreateEmployeeRequest
	if err := c.Bind(&req); err != nil {
		return BadRequestError(c, "リクエスト形式が不正です")
	}

	// Basic validation
	if req.Email == "" {
		return ValidationError(c, "メールアドレスは必須です", map[string]string{"email": "required"})
	}
	if req.Password == "" || len(req.Password) < 8 {
		return ValidationError(c, "パスワードは8文字以上で入力してください", map[string]string{"password": "min=8"})
	}
	if req.Name == "" {
		return ValidationError(c, "名前は必須です", map[string]string{"name": "required"})
	}

	employee, err := h.adminService.CreateEmployee(c.Request().Context(), req.Email, req.Password, req.Name)
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyExists) {
			return ConflictError(c, err.Error())
		}
		return InternalError(c, "従業員の登録に失敗しました")
	}

	return c.JSON(http.StatusCreated, CreateEmployeeResponse{
		Employee: employee,
		Message:  "従業員を登録しました",
	})
}

// GetEmployee handles GET /admin/employees/:id
// Returns a single employee by ID
func (h *AdminHandler) GetEmployee(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return BadRequestError(c, "無効なIDです")
	}

	employee, err := h.adminService.GetEmployee(c.Request().Context(), id)
	if err != nil {
		return NotFoundError(c, "従業員が見つかりません")
	}

	return c.JSON(http.StatusOK, employee)
}

// GetReports handles GET /admin/reports
// Returns attendance report for all employees
func (h *AdminHandler) GetReports(c echo.Context) error {
	startDateStr := c.QueryParam("start_date")
	endDateStr := c.QueryParam("end_date")

	// Parse dates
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

	report, err := h.adminService.GetAttendanceReport(c.Request().Context(), startDate, endDate)
	if err != nil {
		return InternalError(c, "レポートの取得に失敗しました")
	}

	return c.JSON(http.StatusOK, report)
}
