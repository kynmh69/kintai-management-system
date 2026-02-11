-- =============================================================================
-- 勤怠管理システム - Create Users Table
-- =============================================================================

CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(100) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'employee',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Index for login lookup
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- Add check constraint for role
ALTER TABLE users ADD CONSTRAINT check_users_role 
    CHECK (role IN ('employee', 'admin'));

-- Comment on table
COMMENT ON TABLE users IS '従業員・管理者のユーザー情報';
COMMENT ON COLUMN users.email IS 'ログイン用メールアドレス（一意）';
COMMENT ON COLUMN users.password_hash IS 'bcryptでハッシュ化されたパスワード';
COMMENT ON COLUMN users.name IS '表示名';
COMMENT ON COLUMN users.role IS 'ユーザーロール (employee|admin)';
