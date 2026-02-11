# 勤怠管理システム (Timecard System)

従業員の出勤・退勤を管理するWebアプリケーションです。

## 概要

- **バックエンド**: Go 1.25.7 (Echo v4, GORM)
- **フロントエンド**: Next.js 14 (App Router), Tailwind CSS, TypeScript
- **データベース**: PostgreSQL 16
- **セッション管理**: Redis 7

## 機能

### 従業員向け

- ログイン・ログアウト
- 出勤打刻（出勤中の二重打刻防止）
- 退勤打刻（未出勤時・既退勤時のエラー処理）
- 勤怠履歴の確認（月別表示）

### 管理者向け

- 従業員登録
- 全従業員の勤怠レポート表示

## プロジェクト構成

```text
timecard-system/
├── backend/                 # Go バックエンド
│   ├── cmd/server/         # エントリーポイント
│   ├── internal/
│   │   ├── config/         # 設定
│   │   ├── domain/         # ドメインモデル
│   │   ├── handler/        # HTTPハンドラー
│   │   ├── infrastructure/ # DB/キャッシュ接続
│   │   ├── middleware/     # 認証・CORS等
│   │   ├── repository/     # データアクセス層
│   │   └── service/        # ビジネスロジック
│   ├── migrations/         # DBマイグレーション
│   └── Dockerfile
├── frontend/               # Next.js フロントエンド
│   ├── src/
│   │   ├── app/           # App Router ページ
│   │   ├── components/    # UIコンポーネント
│   │   ├── lib/           # ユーティリティ
│   │   └── types/         # TypeScript型定義
│   └── Dockerfile
├── docker-compose.yml      # 開発環境
└── specs/                  # 仕様書
```

## 開発環境のセットアップ

### 必要条件

- Docker & Docker Compose
- Go 1.25+ (ローカル開発時)
- Node.js 20+ (ローカル開発時)

### Docker Composeで起動

```bash
# 全サービスを起動
docker-compose up -d

# ログを確認
docker-compose logs -f

# サービスを停止
docker-compose down
```

サービスURL:

- フロントエンド: `http://localhost:3000`
- バックエンドAPI: `http://localhost:8080`
- PostgreSQL: `localhost:5432`
- Redis: `localhost:6379`

### ローカル開発

**バックエンド:**

```bash
cd backend

# 依存関係インストール
go mod download

# サーバー起動
go run cmd/server/main.go
```

**フロントエンド:**

```bash
cd frontend

# 依存関係インストール
npm install

# 開発サーバー起動
npm run dev
```

## API エンドポイント

### 認証

- `POST /api/v1/auth/login` - ログイン
- `POST /api/v1/auth/logout` - ログアウト
- `GET /api/v1/auth/me` - 現在のユーザー情報

### 勤怠

- `POST /api/v1/attendance/clock-in` - 出勤打刻
- `POST /api/v1/attendance/clock-out` - 退勤打刻
- `GET /api/v1/attendance/today` - 本日の勤怠状況
- `GET /api/v1/attendance/history` - 勤怠履歴

### 管理者

- `GET /api/v1/admin/employees` - 従業員一覧
- `POST /api/v1/admin/employees` - 従業員登録
- `GET /api/v1/admin/employees/:id` - 従業員詳細
- `GET /api/v1/admin/reports` - 勤怠レポート

## 環境変数

### バックエンド

| 変数名 | 説明 | デフォルト |
|--------|------|----------|
| SERVER_PORT | サーバーポート | 8080 |
| DB_HOST | PostgreSQLホスト | localhost |
| DB_PORT | PostgreSQLポート | 5432 |
| DB_USER | DBユーザー | postgres |
| DB_PASSWORD | DBパスワード | password |
| DB_NAME | DB名 | timecard |
| REDIS_HOST | Redisホスト | localhost |
| REDIS_PORT | Redisポート | 6379 |
| SESSION_DURATION | セッション有効期間(時間) | 24 |

### フロントエンド

| 変数名 | 説明 | デフォルト |
|--------|------|----------|
| NEXT_PUBLIC_API_URL | バックエンドAPI URL | `http://localhost:8080` |

## ビジネスルール

1. **出勤打刻**
   - 既に出勤中の場合は再出勤不可
   - 退勤後は再出勤可能（新しい勤怠レコード作成）

2. **退勤打刻**
   - 出勤していない場合は退勤不可
   - 既に退勤済みの場合は再退勤不可

## ライセンス

Private - All rights reserved
