-- =============================================================================
-- 勤怠管理システム - Create Attendances Table
-- =============================================================================

CREATE TABLE IF NOT EXISTS attendances (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    work_date DATE NOT NULL,
    clock_in_at TIMESTAMP WITH TIME ZONE NOT NULL,
    clock_out_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Index for user-based lookups
CREATE INDEX IF NOT EXISTS idx_attendances_user_id ON attendances(user_id);

-- Composite index for user + date lookups (most common query pattern)
CREATE INDEX IF NOT EXISTS idx_attendances_user_date ON attendances(user_id, work_date);

-- Index for date-based reports
CREATE INDEX IF NOT EXISTS idx_attendances_work_date ON attendances(work_date);

-- Comment on table
COMMENT ON TABLE attendances IS '勤怠レコード（出勤・退勤の記録）';
COMMENT ON COLUMN attendances.user_id IS '対象ユーザーID';
COMMENT ON COLUMN attendances.work_date IS '勤務日（JST基準）';
COMMENT ON COLUMN attendances.clock_in_at IS '出勤時刻（UTC）';
COMMENT ON COLUMN attendances.clock_out_at IS '退勤時刻（UTC）、未退勤時はNULL';
