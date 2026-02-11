// =============================================================================
// 勤怠管理システム - API Client
// =============================================================================
// Fetch wrapper with error handling and type safety
// =============================================================================

import type { ErrorResponse, ApiResponse } from '@/types';

// =============================================================================
// Configuration
// =============================================================================

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
const API_PREFIX = '/api/v1';

// =============================================================================
// Types
// =============================================================================

interface RequestOptions extends Omit<RequestInit, 'body'> {
  body?: unknown;
}

// =============================================================================
// Error Handling
// =============================================================================

export class ApiError extends Error {
  constructor(
    public code: string,
    message: string,
    public details?: unknown,
    public status?: number
  ) {
    super(message);
    this.name = 'ApiError';
  }

  static fromResponse(response: ErrorResponse, status?: number): ApiError {
    return new ApiError(response.code, response.error, response.details, status);
  }
}

// =============================================================================
// Fetch Wrapper
// =============================================================================

async function request<T>(endpoint: string, options: RequestOptions = {}): Promise<T> {
  const url = `${API_BASE_URL}${API_PREFIX}${endpoint}`;

  const headers: HeadersInit = {
    'Content-Type': 'application/json',
    ...options.headers,
  };

  const config: RequestInit = {
    ...options,
    headers,
    credentials: 'include', // Include cookies for session
    body: options.body ? JSON.stringify(options.body) : undefined,
  };

  const response = await fetch(url, config);

  // Handle empty responses
  const text = await response.text();
  const data = text ? JSON.parse(text) : null;

  if (!response.ok) {
    const errorResponse = data as ErrorResponse;
    throw ApiError.fromResponse(errorResponse, response.status);
  }

  return data as T;
}

// =============================================================================
// Safe Request (returns ApiResponse)
// =============================================================================

export async function safeRequest<T>(
  endpoint: string,
  options: RequestOptions = {}
): Promise<ApiResponse<T>> {
  try {
    const data = await request<T>(endpoint, options);
    return { success: true, data };
  } catch (error) {
    if (error instanceof ApiError) {
      return {
        success: false,
        error: {
          error: error.message,
          code: error.code,
          details: error.details,
        },
      };
    }
    return {
      success: false,
      error: {
        error: error instanceof Error ? error.message : 'Unknown error',
        code: 'NETWORK_ERROR',
      },
    };
  }
}

// =============================================================================
// HTTP Methods
// =============================================================================

export const api = {
  get: <T>(endpoint: string, options?: RequestOptions) =>
    request<T>(endpoint, { ...options, method: 'GET' }),

  post: <T>(endpoint: string, body?: unknown, options?: RequestOptions) =>
    request<T>(endpoint, { ...options, method: 'POST', body }),

  put: <T>(endpoint: string, body?: unknown, options?: RequestOptions) =>
    request<T>(endpoint, { ...options, method: 'PUT', body }),

  delete: <T>(endpoint: string, options?: RequestOptions) =>
    request<T>(endpoint, { ...options, method: 'DELETE' }),
};

// =============================================================================
// Auth API
// =============================================================================

import type { LoginRequest, LoginResponse, User } from '@/types';

export const authApi = {
  login: (credentials: LoginRequest) => api.post<LoginResponse>('/auth/login', credentials),

  logout: () => api.post<{ message: string }>('/auth/logout'),

  me: () => api.get<User>('/auth/me'),
};

// =============================================================================
// Attendance API
// =============================================================================

import type {
  TodayAttendance,
  ClockInResponse,
  ClockOutResponse,
  AttendanceHistoryParams,
  AttendanceHistoryResponse,
} from '@/types';

export const attendanceApi = {
  getToday: () => api.get<TodayAttendance>('/attendance/today'),

  clockIn: () => api.post<ClockInResponse>('/attendance/clock-in'),

  clockOut: () => api.post<ClockOutResponse>('/attendance/clock-out'),

  getHistory: (params?: AttendanceHistoryParams) => {
    const searchParams = new URLSearchParams();
    if (params?.start_date) searchParams.set('start_date', params.start_date);
    if (params?.end_date) searchParams.set('end_date', params.end_date);
    if (params?.page) searchParams.set('page', params.page.toString());
    if (params?.limit) searchParams.set('limit', params.limit.toString());

    const query = searchParams.toString();
    return api.get<AttendanceHistoryResponse>(`/attendance/history${query ? `?${query}` : ''}`);
  },
};

// =============================================================================
// Admin API
// =============================================================================

import type {
  CreateEmployeeRequest,
  EmployeeListResponse,
  AttendanceReportParams,
  AttendanceReportResponse,
} from '@/types';

export const adminApi = {
  listEmployees: (page = 1, limit = 20) =>
    api.get<EmployeeListResponse>(`/admin/employees?page=${page}&limit=${limit}`),

  createEmployee: (data: CreateEmployeeRequest) =>
    api.post<{ employee: User; message: string }>('/admin/employees', data),

  getReport: (params: AttendanceReportParams) => {
    const searchParams = new URLSearchParams({
      start_date: params.start_date,
      end_date: params.end_date,
    });
    return api.get<AttendanceReportResponse>(`/admin/reports?${searchParams}`);
  },
};
