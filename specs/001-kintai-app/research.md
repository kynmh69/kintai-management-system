# Research: 勤怠管理アプリケーション

**Date**: 2026-02-10  
**Feature**: [spec.md](./spec.md)  
**Plan**: [plan.md](./plan.md)

## Overview

本ドキュメントは、勤怠管理アプリケーションの技術選定とベストプラクティスに関するリサーチ結果をまとめたものである。

---

## 1. Go + Echo + Gorm アーキテクチャ

### Decision: レイヤードアーキテクチャを採用

### Rationale

- **Handler層**: HTTPリクエスト/レスポンスの処理に専念
- **Service層**: ビジネスロジックを集約（二重打刻防止など）
- **Repository層**: データアクセスを抽象化
- **Domain層**: エンティティ定義

この構成により、テスタビリティと保守性が向上する。

### Alternatives Considered

| 選択肢 | 検討理由 | 却下理由 |
| --- | --- | --- |
| クリーンアーキテクチャ | 厳密な依存関係の逆転 | 中規模アプリには過剰な複雑性 |
| Gin Framework | 高パフォーマンス | Echoが指定されているため |
| sqlc | 型安全なSQLクエリ | Gormが指定されているため |

### Best Practices

- Gormでは `Preload` を適切に使用してN+1問題を回避
- トランザクションは `db.Transaction()` で管理
- マイグレーションは `gorm.AutoMigrate` ではなく、golang-migrate を使用

---

## 2. セッション管理（Redis）

### Decision: go-redis/redis + カスタムセッションミドルウェア

### Rationale

- Redisの高速性を活かしたセッション管理
- セッションIDはUUID v4で生成
- セッションデータはJSONでシリアライズ

### Implementation Pattern

```go
// セッション構造
type Session struct {
    UserID    uint      `json:"user_id"`
    Role      string    `json:"role"`
    ExpiresAt time.Time `json:"expires_at"`
}

// キー形式: session:{session_id}
// TTL: 24時間
```

### Security Considerations

- HttpOnly, Secure, SameSite=Strict Cookie設定
- セッションIDのローテーション（ログイン時に新規発行）
- 古いセッションの自動無効化

---

## 3. 認証とパスワードハッシュ

### Decision: bcrypt（cost=12）を使用

### Rationale

- 標準的で実績のあるアルゴリズム
- Goの `golang.org/x/crypto/bcrypt` パッケージを使用
- cost=12はセキュリティと性能のバランスが良い

### Alternatives Considered

| 選択肢 | 検討理由 | 却下理由 |
| --- | --- | --- |
| Argon2 | 最新の推奨アルゴリズム | bcryptで十分、複雑性増加 |
| scrypt | メモリハードアルゴリズム | bcryptの方が広く検証済み |

---

## 4. Next.js + Tailwind CSS フロントエンド

### Decision: App Router + Server Components

### Rationale

- Next.js 14のApp Routerを採用（最新のReactパターン）
- ダッシュボードなど動的なページはClient Component
- 認証状態の管理はCookieベース（HttpOnly）

### State Management

| 用途 | 選択 | 理由 |
| --- | --- | --- |
| サーバー状態 | TanStack Query (React Query) | キャッシュ、再試行、楽観的更新 |
| UIローカル状態 | useState/useReducer | シンプルなUI状態には十分 |
| グローバル状態 | React Context | 認証情報など軽量な共有状態 |

### UI Components Strategy

- Tailwind CSSのユーティリティクラスを基本に
- 共通ボタン、入力フォーム、カードは再利用可能なコンポーネントとして設計
- shadcn/uiは使用せず、シンプルなカスタムコンポーネントで対応

---

## 5. PostgreSQL データベース設計

### Decision: シンプルな正規化スキーマ

### Key Considerations

- `users`テーブル: 従業員と管理者を`role`カラムで区別
- `attendances`テーブル: 1ユーザーが1日に複数レコードを持てる設計
- インデックス: `user_id`, `work_date`, `created_at` に設定

### Timezone Handling

- データベースにはUTC形式で保存
- アプリケーション層でJSTに変換して表示
- `work_date`は日本時間の日付（YYYY-MM-DD形式）で保存

---

## 6. 二重打刻防止ロジック

### Decision: データベースの状態をソースオブトゥルースとする

### Algorithm

```
出勤打刻:
1. 今日の最新勤怠レコードを取得
2. レコードがない → 新規出勤レコード作成（退勤=NULL）
3. レコードあり、退勤=NULL → エラー「既に出勤済みです」
4. レコードあり、退勤≠NULL → 新規出勤レコード作成（再出勤）

退勤打刻:
1. 今日の最新勤怠レコードを取得
2. レコードがない → エラー「出勤していません」
3. レコードあり、退勤=NULL → 退勤時刻を更新
4. レコードあり、退勤≠NULL → エラー「既に退勤済みです」
```

### Concurrency Handling

- トランザクション + 行ロック（`FOR UPDATE`）で競合を防止
- 楽観的ロックは不要（打刻は単一ユーザーの操作）

---

## 7. API設計

### Decision: RESTful API + JSON

### Endpoint Summary

| メソッド | パス | 説明 |
| --- | --- | --- |
| POST | /api/v1/auth/login | ログイン |
| POST | /api/v1/auth/logout | ログアウト |
| GET | /api/v1/auth/me | 現在のユーザー情報 |
| POST | /api/v1/attendance/clock-in | 出勤打刻 |
| POST | /api/v1/attendance/clock-out | 退勤打刻 |
| GET | /api/v1/attendance/today | 今日の勤怠状態 |
| GET | /api/v1/attendance/history | 勤怠履歴 |
| GET | /api/v1/admin/employees | 従業員一覧（管理者） |
| POST | /api/v1/admin/employees | 従業員登録（管理者） |
| GET | /api/v1/admin/reports | 勤怠レポート（管理者） |

### Error Response Format

```json
{
  "error": {
    "code": "ALREADY_CLOCKED_IN",
    "message": "既に出勤済みです"
  }
}
```

---

## 8. テスト戦略

### Decision: テストピラミッドに従う

### Coverage Targets

| レイヤー | ツール | カバレッジ目標 |
| --- | --- | --- |
| Backend Unit | go test + testify | 80%以上 |
| Backend Integration | testcontainers-go | 主要フロー |
| Frontend Unit | Jest + RTL | 80%以上 |
| E2E | Playwright | 主要ユーザーフロー |

### Key Test Scenarios

- 出勤 → 退勤 → 再出勤のフロー
- 二重打刻防止の検証
- セッションタイムアウトの挙動

---

## 9. 開発環境

### Decision: Docker Compose for local development

### Services

| サービス | イメージ | ポート |
| --- | --- | --- |
| backend | カスタムビルド | 8080 |
| frontend | カスタムビルド | 3000 |
| postgres | postgres:16-alpine | 5432 |
| redis | redis:7-alpine | 6379 |

### Hot Reload

- Backend: air（Go live reload）
- Frontend: Next.js built-in

---

## Summary

すべての技術選定において、指定された技術スタック（Go 1.25.7, Echo, Gorm, Next.js, Tailwind CSS, PostgreSQL, Redis）を尊重しつつ、ベストプラクティスに従った実装方針を策定した。NEEDS CLARIFICATIONは存在しない。
