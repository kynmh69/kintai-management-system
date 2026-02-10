# Quickstart: 勤怠管理アプリケーション

**Date**: 2026-02-10  
**Feature**: [spec.md](./spec.md)

## Prerequisites

以下のツールがインストールされていること：

- **Go**: 1.25.7+
- **Node.js**: 20.x+
- **Docker**: 24.x+
- **Docker Compose**: 2.x+
- **Make**: (オプション、便利コマンド用)

## Quick Start (Docker Compose)

### 1. リポジトリをクローン

```bash
git clone https://github.com/kynmh69/kintai-management-system.git
cd kintai-management-system
git checkout 001-kintai-app
```

### 2. 環境変数ファイルを作成

```bash
cp .env.example .env
```

`.env` ファイルの内容例：

```env
# Database
POSTGRES_HOST=postgres
POSTGRES_PORT=5432
POSTGRES_USER=kintai
POSTGRES_PASSWORD=kintai_password
POSTGRES_DB=kintai_db

# Redis
REDIS_HOST=redis
REDIS_PORT=6379

# Backend
BACKEND_PORT=8080
SESSION_SECRET=your-secret-key-change-in-production
SESSION_TTL=86400

# Frontend
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

### 3. Docker Composeで起動

```bash
docker compose up -d
```

### 4. マイグレーションとシードデータ投入

```bash
docker compose exec backend go run cmd/migrate/main.go up
docker compose exec backend go run cmd/seed/main.go
```

### 5. アクセス

- **フロントエンド**: http://localhost:3000
- **バックエンドAPI**: http://localhost:8080/api/v1
- **API ドキュメント**: http://localhost:8080/swagger/index.html

### 初期ログイン情報

| ロール | Email | Password |
| --- | --- | --- |
| 管理者 | `admin@example.com` | `Admin123!` |
| 従業員 | `employee@example.com` | `Employee123!` |

---

## Development Setup (ローカル開発)

### Backend (Go)

```bash
cd backend

# 依存関係インストール
go mod download

# 環境変数設定
export POSTGRES_HOST=localhost
export POSTGRES_PORT=5432
export REDIS_HOST=localhost
export REDIS_PORT=6379

# ホットリロードで起動 (airを使用)
go install github.com/air-verse/air@latest
air
```

### Frontend (Next.js)

```bash
cd frontend

# 依存関係インストール
npm install

# 開発サーバー起動
npm run dev
```

### Infrastructure Only (PostgreSQL + Redis)

```bash
docker compose up -d postgres redis
```

---

## Useful Commands

### Backend

```bash
# テスト実行
cd backend
go test ./...

# カバレッジ付きテスト
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# リント
golangci-lint run

# マイグレーション作成
migrate create -ext sql -dir migrations -seq <migration_name>
```

### Frontend

```bash
cd frontend

# テスト実行
npm test

# E2Eテスト
npm run test:e2e

# リント
npm run lint

# ビルド
npm run build
```

### Docker

```bash
# ログ確認
docker compose logs -f backend
docker compose logs -f frontend

# コンテナに入る
docker compose exec backend sh
docker compose exec frontend sh

# 再ビルド
docker compose build --no-cache

# 完全クリーンアップ
docker compose down -v
```

---

## API Quick Reference

### 認証

```bash
# ログイン
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "employee@example.com", "password": "Employee123!"}' \
  -c cookies.txt

# 現在のユーザー情報
curl http://localhost:8080/api/v1/auth/me \
  -b cookies.txt
```

### 勤怠打刻

```bash
# 出勤
curl -X POST http://localhost:8080/api/v1/attendance/clock-in \
  -b cookies.txt

# 退勤
curl -X POST http://localhost:8080/api/v1/attendance/clock-out \
  -b cookies.txt

# 今日の状態確認
curl http://localhost:8080/api/v1/attendance/today \
  -b cookies.txt
```

---

## Project Structure Overview

```text
.
├── backend/
│   ├── cmd/
│   │   ├── server/          # メインエントリーポイント
│   │   ├── migrate/         # マイグレーションCLI
│   │   └── seed/            # シードデータCLI
│   ├── internal/
│   │   ├── config/          # 設定
│   │   ├── domain/          # エンティティ
│   │   ├── repository/      # データアクセス
│   │   ├── service/         # ビジネスロジック
│   │   ├── handler/         # HTTPハンドラー
│   │   ├── middleware/      # ミドルウェア
│   │   └── infrastructure/  # DB/Redis接続
│   ├── migrations/          # SQLマイグレーション
│   └── tests/
├── frontend/
│   ├── src/
│   │   ├── app/             # Next.js App Router
│   │   ├── components/      # Reactコンポーネント
│   │   ├── lib/             # ユーティリティ
│   │   └── types/           # TypeScript型定義
│   └── tests/
├── specs/                   # 仕様書
├── docker-compose.yml
└── .env.example
```

---

## Troubleshooting

### ポートが既に使用されている

```bash
# 使用中のポートを確認
lsof -i :8080
lsof -i :3000

# プロセスを終了
kill -9 <PID>
```

### データベース接続エラー

```bash
# PostgreSQLの状態確認
docker compose ps postgres

# ログ確認
docker compose logs postgres
```

### Redisセッションエラー

```bash
# Redisの状態確認
docker compose exec redis redis-cli ping
```

---

## Next Steps

1. `/speckit.tasks` コマンドでタスク一覧を生成
2. Phase 1 (Setup) のタスクから実装開始
3. 各ユーザーストーリーを独立して実装・テスト
