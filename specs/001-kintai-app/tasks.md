# Tasks: 勤怠管理アプリケーション

**Input**: Design documents from `/specs/001-kintai-app/`
**Prerequisites**: plan.md ✅, spec.md ✅, research.md ✅, data-model.md ✅, contracts/ ✅

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Backend**: `backend/` at repository root
- **Frontend**: `frontend/` at repository root

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [X] T001 Create backend project structure with `backend/cmd/server/main.go`, `backend/internal/` directories per plan.md
- [X] T002 Initialize Go module with `go mod init` in `backend/go.mod` and add Echo, Gorm, go-redis dependencies
- [X] T003 [P] Create frontend project structure with `npx create-next-app@14` in `frontend/` with App Router and TypeScript
- [X] T004 [P] Install frontend dependencies: Tailwind CSS, TanStack Query in `frontend/package.json`
- [X] T005 [P] Configure ESLint and Prettier for frontend in `frontend/.eslintrc.json` and `frontend/.prettierrc`
- [X] T006 [P] Configure golangci-lint for backend in `backend/.golangci.yml`
- [X] T007 Create `docker-compose.yml` with PostgreSQL, Redis, backend, frontend services
- [X] T008 Create `.env.example` with all required environment variables
- [X] T009 [P] Create `backend/Dockerfile` for Go application
- [X] T010 [P] Create `frontend/Dockerfile` for Next.js application

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T011 Implement configuration management in `backend/internal/config/config.go` (env vars, DB, Redis settings)
- [X] T012 Implement PostgreSQL connection in `backend/internal/infrastructure/database/postgres.go` using Gorm
- [X] T013 [P] Implement Redis connection in `backend/internal/infrastructure/cache/redis.go` using go-redis
- [X] T014 Create User entity in `backend/internal/domain/user.go` with Gorm tags per data-model.md
- [X] T015 [P] Create Attendance entity in `backend/internal/domain/attendance.go` with Gorm tags per data-model.md
- [X] T016 Create migration `backend/migrations/000001_create_users_table.up.sql` and `.down.sql`
- [X] T017 [P] Create migration `backend/migrations/000002_create_attendances_table.up.sql` and `.down.sql`
- [X] T018 Create migration CLI in `backend/cmd/migrate/main.go` using golang-migrate
- [X] T019 Create seed data CLI in `backend/cmd/seed/main.go` for initial admin user
- [X] T020 Implement Echo server setup in `backend/cmd/server/main.go` with route groups (`/api/v1/`)
- [X] T021 [P] Create TypeScript types in `frontend/src/types/index.ts` matching API response schemas
- [X] T022 [P] Implement API client base in `frontend/src/lib/api.ts` with fetch wrapper and error handling
- [X] T023 Implement error response format in `backend/internal/handler/error.go` per contracts/api.yaml
- [X] T024 [P] Create shared UI components: Button, Input, Card in `frontend/src/components/ui/`
- [X] T025 [P] Configure TanStack Query provider in `frontend/src/app/layout.tsx`

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 3 - ユーザー認証 (Priority: P1) 🎯 MVP

**Goal**: 従業員がメール/パスワードでログインし、セッションを開始できる

**Independent Test**: メールアドレスとパスワードでログインし、自分のダッシュボードにアクセスできることを確認

### Implementation for User Story 3 (認証)

- [X] T026 [US3] Implement UserRepository in `backend/internal/repository/user_repository.go` (FindByEmail, Create)
- [X] T027 [US3] Implement session management in `backend/internal/infrastructure/cache/session.go` (Create, Get, Delete, Refresh)
- [X] T028 [US3] Implement AuthService in `backend/internal/service/auth_service.go` (Login, Logout, ValidateSession)
- [X] T029 [US3] Implement password hashing utilities in `backend/internal/service/password.go` using bcrypt
- [X] T030 [US3] Implement auth middleware in `backend/internal/middleware/auth_middleware.go` (session validation, cookie handling)
- [X] T031 [US3] Implement AuthHandler in `backend/internal/handler/auth_handler.go` (POST /login, POST /logout, GET /me)
- [X] T032 [US3] Register auth routes in `backend/cmd/server/main.go`
- [X] T033 [P] [US3] Create LoginForm component in `frontend/src/components/auth/LoginForm.tsx`
- [X] T034 [P] [US3] Implement auth context in `frontend/src/lib/auth.tsx` (useAuth hook, AuthProvider)
- [X] T035 [US3] Create login page in `frontend/src/app/page.tsx` with LoginForm integration
- [X] T036 [US3] Create dashboard layout in `frontend/src/app/dashboard/layout.tsx` with auth protection
- [X] T037 [US3] Add logout functionality to dashboard header

**Checkpoint**: User can login, see dashboard, and logout. Session persists across page refreshes.

---

## Phase 4: User Story 1 - 出勤打刻 (Priority: P1) 🎯 MVP

**Goal**: 従業員が出勤ボタンを押して出勤時刻を記録できる（二重打刻防止付き）

**Independent Test**: ログイン後、出勤ボタンを押して出勤時刻が記録されることを確認

### Implementation for User Story 1 (出勤)

- [X] T038 [US1] Implement AttendanceRepository in `backend/internal/repository/attendance_repository.go` (Create, FindLatestByUserAndDate, Update)
- [X] T039 [US1] Implement AttendanceService.ClockIn in `backend/internal/service/attendance_service.go` with duplicate prevention logic
- [X] T040 [US1] Implement AttendanceService.GetTodayStatus in `backend/internal/service/attendance_service.go`
- [X] T041 [US1] Implement AttendanceHandler.ClockIn in `backend/internal/handler/attendance_handler.go` (POST /attendance/clock-in)
- [X] T042 [US1] Implement AttendanceHandler.GetToday in `backend/internal/handler/attendance_handler.go` (GET /attendance/today)
- [X] T043 [US1] Register attendance routes in `backend/cmd/server/main.go`
- [X] T044 [P] [US1] Create ClockInButton component in `frontend/src/components/attendance/ClockInButton.tsx`
- [X] T045 [P] [US1] Create AttendanceStatus component in `frontend/src/components/attendance/AttendanceStatus.tsx`
- [X] T046 [US1] Create dashboard page in `frontend/src/app/dashboard/page.tsx` with clock-in functionality
- [X] T047 [US1] Add error handling for duplicate clock-in (show "既に出勤済みです" message)

**Checkpoint**: Employee can clock in, see status. Duplicate clock-in is prevented with error message.

---

## Phase 5: User Story 2 - 退勤打刻 (Priority: P1) 🎯 MVP

**Goal**: 従業員が退勤ボタンを押して退勤時刻を記録できる（二重打刻防止・再出勤可能）

**Independent Test**: 出勤済みの従業員が退勤ボタンを押して退勤時刻が記録されることを確認

### Implementation for User Story 2 (退勤)

- [X] T048 [US2] Implement AttendanceService.ClockOut in `backend/internal/service/attendance_service.go` with validation logic
- [X] T049 [US2] Implement AttendanceHandler.ClockOut in `backend/internal/handler/attendance_handler.go` (POST /attendance/clock-out)
- [X] T050 [P] [US2] Create ClockOutButton component in `frontend/src/components/attendance/ClockOutButton.tsx`
- [X] T051 [US2] Update dashboard page with clock-out functionality in `frontend/src/app/dashboard/page.tsx`
- [X] T052 [US2] Add error handling for not clocked in ("出勤していません") and already clocked out ("既に退勤済みです")
- [X] T053 [US2] Update AttendanceStatus to show work duration after clock-out

**Checkpoint**: Full clock-in/clock-out flow works. Re-clock-in after clock-out creates new record.

---

## Phase 6: User Story 4 - 勤怠履歴の確認 (Priority: P2)

**Goal**: 従業員が過去の勤怠記録を日付順に確認できる

**Independent Test**: ログイン後、勤怠履歴ページで過去の出退勤記録が日付順に表示される

### Implementation for User Story 4 (履歴)

- [X] T054 [US4] Implement AttendanceRepository.FindByUserAndPeriod in `backend/internal/repository/attendance_repository.go`
- [X] T055 [US4] Implement AttendanceService.GetHistory in `backend/internal/service/attendance_service.go` with pagination
- [X] T056 [US4] Implement AttendanceHandler.GetHistory in `backend/internal/handler/attendance_handler.go` (GET /attendance/history)
- [X] T057 [P] [US4] Create AttendanceTable component in `frontend/src/components/attendance/AttendanceTable.tsx`
- [X] T058 [P] [US4] Create MonthPicker component in `frontend/src/components/ui/MonthPicker.tsx`
- [X] T059 [US4] Create history page in `frontend/src/app/dashboard/history/page.tsx` with filtering by month
- [X] T060 [US4] Add navigation link to history page in dashboard layout

**Checkpoint**: Employee can view their attendance history with monthly filtering.

---

## Phase 7: User Story 5 - 従業員登録（管理者） (Priority: P2)

**Goal**: 管理者が新しい従業員をシステムに登録できる

**Independent Test**: 管理者がログイン後、従業員登録フォームから新規従業員を追加し、その従業員がログインできる

### Implementation for User Story 5 (従業員登録)

- [X] T061 [US5] Implement admin role check middleware in `backend/internal/middleware/auth_middleware.go` (RequireAdmin)
- [X] T062 [US5] Implement UserRepository.Create in `backend/internal/repository/user_repository.go`
- [X] T063 [US5] Implement AdminService.CreateEmployee in `backend/internal/service/admin_service.go`
- [X] T064 [US5] Implement AdminService.ListEmployees in `backend/internal/service/admin_service.go` with pagination
- [X] T065 [US5] Implement AdminHandler in `backend/internal/handler/admin_handler.go` (GET/POST /admin/employees)
- [X] T066 [US5] Register admin routes with role protection in `backend/cmd/server/main.go`
- [X] T067 [P] [US5] Create EmployeeForm component in `frontend/src/components/admin/EmployeeForm.tsx`
- [X] T068 [P] [US5] Create EmployeeList component in `frontend/src/components/admin/EmployeeList.tsx`
- [X] T069 [US5] Create admin employees page in `frontend/src/app/dashboard/admin/employees/page.tsx`
- [X] T070 [US5] Add admin navigation conditionally based on user role

**Checkpoint**: Admin can register new employees. Duplicate email returns error. New employee can login.

---

## Phase 8: User Story 6 - 勤怠レポート（管理者） (Priority: P3)

**Goal**: 管理者が全従業員の勤怠サマリーを確認できる

**Independent Test**: 管理者がログイン後、レポートページで全従業員の勤怠サマリーが表示される

### Implementation for User Story 6 (レポート)

- [X] T071 [US6] Implement AttendanceRepository.GetSummaryByPeriod in `backend/internal/repository/attendance_repository.go`
- [X] T072 [US6] Implement AdminService.GetAttendanceReport in `backend/internal/service/admin_service.go`
- [X] T073 [US6] Implement AdminHandler.GetReports in `backend/internal/handler/admin_handler.go` (GET /admin/reports)
- [X] T074 [P] [US6] Create ReportSummaryCard component in `frontend/src/components/admin/ReportSummaryCard.tsx`
- [X] T075 [P] [US6] Create EmployeeReportTable component in `frontend/src/components/admin/EmployeeReportTable.tsx`
- [X] T076 [US6] Create admin reports page in `frontend/src/app/admin/reports/page.tsx` with period selection
- [X] T077 [US6] Add drill-down to individual employee detail

**Checkpoint**: Admin can view attendance report for all employees with summary statistics.

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [X] T078 [P] Add structured logging using zerolog in `backend/internal/infrastructure/logger/`
- [X] T079 [P] Add request ID middleware for tracing in `backend/internal/middleware/request_id.go`
- [X] T080 [P] Add CORS middleware configuration in `backend/internal/middleware/cors.go`
- [X] T081 [P] Add response time monitoring to all handlers
- [X] T082 [P] Create 404 and error pages in `frontend/src/app/not-found.tsx` and `frontend/src/app/error.tsx`
- [X] T083 [P] Add loading states and skeletons to all data-fetching components
- [X] T084 Run quickstart.md validation - verify all setup steps work
- [X] T085 [P] Add README.md with project overview and development instructions
- [X] T086 Security review: verify password hashing, session security, HTTPS in production config

---

## Dependencies & Execution Order

### Phase Dependencies

```text
Phase 1 (Setup) ──────────────────────────────────────────►
                                                           │
Phase 2 (Foundational) ◄───────────────────────────────────┘
     │
     ├──► Phase 3 (US3: 認証) ◄── Required first, enables login
     │         │
     │         ▼
     ├──► Phase 4 (US1: 出勤) ◄── Depends on US3 for auth
     │         │
     │         ▼
     ├──► Phase 5 (US2: 退勤) ◄── Depends on US1 for clock-in
     │         │
     │         ▼
     ├──► Phase 6 (US4: 履歴) ◄── Can run parallel with US5/US6
     │         │
     ├──► Phase 7 (US5: 従業員登録) ◄── Can run parallel with US4/US6
     │         │
     └──► Phase 8 (US6: レポート) ◄── Can run parallel with US4/US5
                 │
                 ▼
         Phase 9 (Polish)
```

### User Story Dependencies

| Story | Depends On | Can Parallel With |
| --- | --- | --- |
| US3 (認証) | Foundational | None (must be first) |
| US1 (出勤) | US3 | None (core flow) |
| US2 (退勤) | US1 | None (core flow) |
| US4 (履歴) | US1, US2 | US5, US6 |
| US5 (従業員登録) | US3 | US4, US6 |
| US6 (レポート) | US3, some attendance data | US4, US5 |

### Parallel Opportunities Per Phase

**Phase 1 (Setup)**:
- T003, T004, T005, T006 can run in parallel (frontend/backend independent)
- T009, T010 can run in parallel (separate Dockerfiles)

**Phase 2 (Foundational)**:
- T012, T013 can run in parallel (Postgres/Redis connections)
- T014, T015 can run in parallel (different entity files)
- T016, T017 can run in parallel (different migration files)
- T021, T022, T024, T025 can run in parallel (frontend tasks)

**Phase 3+ (User Stories)**:
- Frontend components marked [P] can run in parallel within each story
- Once US3 complete, US4/US5/US6 can be worked in parallel by different developers

---

## Task Summary

| Phase | Tasks | Story |
| --- | --- | --- |
| Phase 1: Setup | T001-T010 (10 tasks) | - |
| Phase 2: Foundational | T011-T025 (15 tasks) | - |
| Phase 3: 認証 | T026-T037 (12 tasks) | US3 |
| Phase 4: 出勤 | T038-T047 (10 tasks) | US1 |
| Phase 5: 退勤 | T048-T053 (6 tasks) | US2 |
| Phase 6: 履歴 | T054-T060 (7 tasks) | US4 |
| Phase 7: 従業員登録 | T061-T070 (10 tasks) | US5 |
| Phase 8: レポート | T071-T077 (7 tasks) | US6 |
| Phase 9: Polish | T078-T086 (9 tasks) | - |
| **Total** | **86 tasks** | |

---

## Implementation Strategy

### MVP Scope (Recommended First Delivery)

1. **Phase 1**: Setup (all 10 tasks)
2. **Phase 2**: Foundational (all 15 tasks)
3. **Phase 3**: US3 認証 (12 tasks)
4. **Phase 4**: US1 出勤 (10 tasks)
5. **Phase 5**: US2 退勤 (6 tasks)

**MVP Total**: 53 tasks → Delivers: Login, Clock-in, Clock-out

### Incremental Delivery

| Increment | User Stories | Cumulative Value |
| --- | --- | --- |
| MVP | US3 + US1 + US2 | 基本的な出退勤が可能 |
| +History | US4 | 従業員が履歴確認可能 |
| +Admin | US5 | 管理者が従業員追加可能 |
| +Reports | US6 | 管理者がレポート確認可能 |
| Polish | - | プロダクション品質 |
