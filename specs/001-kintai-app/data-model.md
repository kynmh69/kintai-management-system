# Data Model: 勤怠管理アプリケーション

**Date**: 2026-02-10  
**Feature**: [spec.md](./spec.md)

## Overview

本ドキュメントでは、勤怠管理アプリケーションのデータモデルを定義する。

---

## Entities

### 1. User (ユーザー)

システムを利用するユーザー（従業員・管理者）を表す。

| Field | Type | Constraints | Description |
| --- | --- | --- | --- |
| id | BIGSERIAL | PRIMARY KEY | 一意識別子 |
| email | VARCHAR(255) | UNIQUE, NOT NULL | ログイン用メールアドレス |
| password_hash | VARCHAR(255) | NOT NULL | bcryptハッシュ化されたパスワード |
| name | VARCHAR(100) | NOT NULL | 表示名 |
| role | VARCHAR(20) | NOT NULL, DEFAULT 'employee' | 'employee' または 'admin' |
| created_at | TIMESTAMP WITH TIME ZONE | NOT NULL, DEFAULT NOW() | 作成日時（UTC） |
| updated_at | TIMESTAMP WITH TIME ZONE | NOT NULL, DEFAULT NOW() | 更新日時（UTC） |

**Indexes**:

- `idx_users_email` (email) - ログイン時の検索高速化

**Validation Rules**:

- email: 有効なメールアドレス形式
- password: 最低8文字、英数字含む
- role: 'employee' または 'admin' のみ許可

---

### 2. Attendance (勤怠レコード)

1回の出退勤セットを表す。1ユーザーが1日に複数レコードを持つことが可能。

| Field | Type | Constraints | Description |
| --- | --- | --- | --- |
| id | BIGSERIAL | PRIMARY KEY | 一意識別子 |
| user_id | BIGINT | NOT NULL, FOREIGN KEY → users.id | 対象ユーザー |
| work_date | DATE | NOT NULL | 勤務日（JST基準） |
| clock_in_at | TIMESTAMP WITH TIME ZONE | NOT NULL | 出勤時刻（UTC） |
| clock_out_at | TIMESTAMP WITH TIME ZONE | NULLABLE | 退勤時刻（UTC）、未退勤時はNULL |
| created_at | TIMESTAMP WITH TIME ZONE | NOT NULL, DEFAULT NOW() | 作成日時 |
| updated_at | TIMESTAMP WITH TIME ZONE | NOT NULL, DEFAULT NOW() | 更新日時 |

**Indexes**:

- `idx_attendances_user_id` (user_id) - ユーザー別検索
- `idx_attendances_user_date` (user_id, work_date) - ユーザー×日付検索
- `idx_attendances_work_date` (work_date) - 日付別レポート

**Business Rules**:

- `clock_in_at` は常に存在する（出勤時に作成）
- `clock_out_at` がNULLの場合、未退勤状態
- 同一ユーザーで `clock_out_at` がNULLのレコードは最大1件

---

## State Transitions

### 勤怠状態遷移

```text
┌─────────────┐
│  NOT_WORKING │ ← 初期状態（今日のレコードなし）
└──────┬──────┘
       │ clock-in
       ▼
┌─────────────┐
│   WORKING   │ ← 出勤中（clock_out_at = NULL）
└──────┬──────┘
       │ clock-out
       ▼
┌─────────────┐
│   FINISHED  │ ← 退勤済み（clock_out_at ≠ NULL）
└──────┬──────┘
       │ clock-in (再出勤)
       ▼
┌─────────────┐
│   WORKING   │ ← 新規レコードで出勤中
└─────────────┘
```

### 状態判定ロジック

```text
today_records = 今日のwork_dateを持つレコード（最新順）

if today_records.empty():
    状態 = NOT_WORKING
elif today_records.first().clock_out_at == NULL:
    状態 = WORKING
else:
    状態 = FINISHED
```

---

## Relationships

```text
┌─────────────┐          ┌─────────────────┐
│    User     │ 1 ─── * │   Attendance    │
│             │          │                 │
│ id          │◄─────────│ user_id         │
│ email       │          │ work_date       │
│ name        │          │ clock_in_at     │
│ role        │          │ clock_out_at    │
└─────────────┘          └─────────────────┘
```

- **User → Attendance**: 1対多
  - 1ユーザーは複数の勤怠レコードを持つ
  - 削除時: CASCADE（ユーザー削除で勤怠も削除）

---

## Session (Redis)

セッション情報はRedisに保存され、PostgreSQLには永続化しない。

**Key Pattern**: `session:{session_id}`

**Value Structure** (JSON):

```json
{
  "user_id": 123,
  "email": "user@example.com",
  "name": "山田太郎",
  "role": "employee",
  "created_at": "2026-02-10T09:00:00Z"
}
```

**TTL**: 86400秒（24時間）

---

## Migration Strategy

### Migration Files

```text
migrations/
├── 000001_create_users_table.up.sql
├── 000001_create_users_table.down.sql
├── 000002_create_attendances_table.up.sql
├── 000002_create_attendances_table.down.sql
└── 000003_seed_admin_user.up.sql
```

### Seed Data

初期管理者ユーザー:

- email: admin@example.com
- password: Admin123! (bcryptハッシュ化)
- role: admin

---

## Go Struct Definitions

```go
// internal/domain/user.go
type User struct {
    ID           uint      `gorm:"primaryKey"`
    Email        string    `gorm:"uniqueIndex;size:255;not null"`
    PasswordHash string    `gorm:"size:255;not null"`
    Name         string    `gorm:"size:100;not null"`
    Role         string    `gorm:"size:20;not null;default:employee"`
    CreatedAt    time.Time `gorm:"not null"`
    UpdatedAt    time.Time `gorm:"not null"`
    
    Attendances []Attendance `gorm:"foreignKey:UserID"`
}

// internal/domain/attendance.go
type Attendance struct {
    ID         uint       `gorm:"primaryKey"`
    UserID     uint       `gorm:"not null;index"`
    WorkDate   time.Time  `gorm:"type:date;not null;index"`
    ClockInAt  time.Time  `gorm:"not null"`
    ClockOutAt *time.Time `gorm:"default:null"`
    CreatedAt  time.Time  `gorm:"not null"`
    UpdatedAt  time.Time  `gorm:"not null"`
    
    User User `gorm:"foreignKey:UserID"`
}
```

---

## TypeScript Type Definitions

```typescript
// frontend/src/types/index.ts
interface User {
  id: number;
  email: string;
  name: string;
  role: 'employee' | 'admin';
  createdAt: string;
}

interface Attendance {
  id: number;
  userId: number;
  workDate: string; // YYYY-MM-DD
  clockInAt: string; // ISO 8601
  clockOutAt: string | null; // ISO 8601 or null
  workDuration?: number; // minutes, calculated
}

type AttendanceStatus = 'not_working' | 'working' | 'finished';
```
