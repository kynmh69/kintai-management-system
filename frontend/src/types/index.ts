// =============================================================================
// 勤怠管理システム - TypeScript Types
// =============================================================================
// API response types matching backend contracts/api.yaml
// =============================================================================

// =============================================================================
// Common Types
// =============================================================================

export type UserRole = 'employee' | 'admin';

export type AttendanceStatus = 'NOT_WORKING' | 'WORKING' | 'FINISHED';

// =============================================================================
// Error Response
// =============================================================================

export interface ErrorResponse {
  error: string;
  code: string;
  details?: unknown;
}

// =============================================================================
// User Types
// =============================================================================

export interface User {
  id: number;
  email: string;
  name: string;
  role: UserRole;
  created_at: string;
  updated_at: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface LoginResponse {
  user: User;
  message: string;
}

export interface CreateEmployeeRequest {
  email: string;
  password: string;
  name: string;
}

// =============================================================================
// Attendance Types
// =============================================================================

export interface Attendance {
  id: number;
  user_id: number;
  work_date: string;
  clock_in_at: string;
  clock_out_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface TodayAttendance {
  status: AttendanceStatus;
  attendance: Attendance | null;
}

export interface ClockInResponse {
  attendance: Attendance;
  message: string;
}

export interface ClockOutResponse {
  attendance: Attendance;
  message: string;
}

export interface AttendanceHistoryParams {
  start_date?: string;
  end_date?: string;
  page?: number;
  limit?: number;
}

export interface AttendanceHistoryResponse {
  attendances: Attendance[];
  total: number;
  page: number;
  limit: number;
}

// =============================================================================
// Admin Types
// =============================================================================

export interface Employee {
  id: number;
  email: string;
  name: string;
  role: UserRole;
  created_at: string;
}

export interface EmployeeListResponse {
  employees: Employee[];
  total: number;
  page: number;
  limit: number;
}

export interface AttendanceReportParams {
  start_date: string;
  end_date: string;
}

export interface EmployeeAttendanceSummary {
  user_id: number;
  user_name: string;
  total_days: number;
  total_hours: number;
}

export interface AttendanceReportResponse {
  summaries: EmployeeAttendanceSummary[];
  period: {
    start_date: string;
    end_date: string;
  };
}

// =============================================================================
// API Response Wrapper
// =============================================================================

export type ApiResponse<T> = { success: true; data: T } | { success: false; error: ErrorResponse };
