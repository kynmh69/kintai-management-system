# Implementation Plan: 勤怠管理アプリケーション

**Branch**: `001-kintai-app` | **Date**: 2026-02-10 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-kintai-app/spec.md`

## Summary

従業員が出勤・退勤を打刻し、勤怠履歴を確認できるWebアプリケーションを構築する。
バックエンドはGo言語（Echo + Gorm）でRESTful APIを提供し、フロントエンドはNext.js + Tailwind CSSでSPAを構築する。
セッション管理はRedis、データ永続化はPostgreSQLを使用する。
二重打刻防止と退勤後の再出勤をビジネスロジックとして実装する。

## Technical Context

**Language/Version**: Go 1.25.7 (Backend), TypeScript 5.x / Node.js 20+ (Frontend)  
**Primary Dependencies**:
- Backend: Echo v4 (Web Framework), Gorm (ORM), go-redis (Redis Client)
- Frontend: Next.js 14 (App Router), Tailwind CSS 3.x, React 18
**Storage**: PostgreSQL 16 (主データ), Redis 7 (セッション管理)  
**Testing**:
- Backend: go test, testify
- Frontend: Jest, React Testing Library, Playwright (E2E)
**Target Platform**: Linux server (Docker), Web browsers (Chrome, Firefox, Safari, Edge)
**Project Type**: Web application (frontend + backend)  
**Performance Goals**: 1000同時ユーザー、API p95 < 200ms  
**Constraints**: API p95 < 200ms (読み取り), p95 < 500ms (書き込み), FCP < 1.5秒  
**Scale/Scope**: 1000ユーザー、3画面 (ログイン、ダッシュボード、履歴) + 管理画面

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Pre-Phase 0 Check (2026-02-10)

| 原則 | 要件 | 計画での対応 | 状態 |
| --- | --- | --- | --- |
| I. Code Quality | 可読性・保守性・一貫性 | Go標準レイアウト、ESLint/Prettier設定、コードレビュー必須 | ✅ PASS |
| II. Test Standards | 80%カバレッジ、単体/統合/E2Eテスト | テストファイル構成を明示、CI/CDでカバレッジチェック | ✅ PASS |
| III. UX Consistency | 共通コンポーネント、レスポンシブ | Tailwind CSS + 共通コンポーネント設計 | ✅ PASS |
| IV. Performance | API p95 < 200ms, 1000同時ユーザー | Gormクエリ最適化、Redisセッション、インデックス設計 | ✅ PASS |

**結果**: すべてのゲートをパス。Phase 0に進行可能。

## Project Structure

### Documentation (this feature)

```text
specs/001-kintai-app/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output (OpenAPI specs)
│   └── api.yaml
└── tasks.md             # Phase 2 output (/speckit.tasks command)
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   └── server/
│       └── main.go              # エントリーポイント
├── internal/
│   ├── config/
│   │   └── config.go            # 設定管理
│   ├── domain/
│   │   ├── user.go              # ユーザーエンティティ
│   │   └── attendance.go        # 勤怠エンティティ
│   ├── repository/
│   │   ├── user_repository.go
│   │   └── attendance_repository.go
│   ├── service/
│   │   ├── auth_service.go      # 認証サービス
│   │   └── attendance_service.go # 勤怠サービス
│   ├── handler/
│   │   ├── auth_handler.go
│   │   └── attendance_handler.go
│   ├── middleware/
│   │   └── auth_middleware.go   # セッション検証
│   └── infrastructure/
│       ├── database/
│       │   └── postgres.go
│       └── cache/
│           └── redis.go
├── tests/
│   ├── unit/
│   ├── integration/
│   └── e2e/
├── go.mod
├── go.sum
└── Dockerfile

frontend/
├── src/
│   ├── app/
│   │   ├── layout.tsx
│   │   ├── page.tsx             # ログインページ
│   │   ├── dashboard/
│   │   │   └── page.tsx         # ダッシュボード
│   │   ├── history/
│   │   │   └── page.tsx         # 勤怠履歴
│   │   └── admin/
│   │       ├── employees/
│   │       │   └── page.tsx     # 従業員管理
│   │       └── reports/
│   │           └── page.tsx     # レポート
│   ├── components/
│   │   ├── ui/                  # 共通UIコンポーネント
│   │   ├── auth/
│   │   └── attendance/
│   ├── lib/
│   │   ├── api.ts               # APIクライアント
│   │   └── auth.ts              # 認証ユーティリティ
│   └── types/
│       └── index.ts
├── tests/
│   ├── unit/
│   └── e2e/
├── package.json
├── tailwind.config.ts
├── next.config.js
└── Dockerfile

docker-compose.yml                # 開発環境構成
```

**Structure Decision**: Web application構成を採用。バックエンド（Go）とフロントエンド（Next.js）を分離し、
RESTful APIで通信する。これにより、独立したデプロイとスケーリングが可能になる。

## Post-Phase 1 Constitution Check (2026-02-10)

| 原則 | 設計での対応 | 状態 |
| --- | --- | --- |
| I. Code Quality | レイヤードアーキテクチャ採用（Handler/Service/Repository）、SRP遵守 | ✅ PASS |
| II. Test Standards | テストディレクトリ構成明示（unit/integration/e2e）、80%カバレッジ目標 | ✅ PASS |
| III. UX Consistency | 共通UIコンポーネント（components/ui/）、Tailwind CSS統一スタイル | ✅ PASS |
| IV. Performance | Redisセッション、DBインデックス設計、N+1防止ガイドライン | ✅ PASS |

**結果**: すべてのゲートをパス。Phase 2（タスク生成）に進行可能。

## Complexity Tracking

> 憲章違反なし。複雑性の正当化は不要。
