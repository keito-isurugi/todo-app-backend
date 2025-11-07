-- UUID拡張を有効化
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- todosテーブル作成
CREATE TABLE IF NOT EXISTS todos (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(100) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'TODO',
    priority VARCHAR(10) NOT NULL DEFAULT 'MEDIUM',
    due_date TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    -- CHECK制約
    CONSTRAINT chk_title_not_empty CHECK (LENGTH(TRIM(title)) > 0),
    CONSTRAINT chk_title_length CHECK (LENGTH(title) <= 100),
    CONSTRAINT chk_description_length CHECK (description IS NULL OR LENGTH(description) <= 1000),
    CONSTRAINT chk_status_values CHECK (status IN ('TODO', 'IN_PROGRESS', 'DONE')),
    CONSTRAINT chk_priority_values CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH'))
    -- 期限日時のチェック制約は削除（過去の期限も許可する）
    -- CONSTRAINT chk_due_date_after_created CHECK (due_date IS NULL OR due_date >= created_at)
);

-- インデックス作成
CREATE INDEX idx_todos_status ON todos(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_priority ON todos(priority) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_status_priority ON todos(status, priority) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_due_date ON todos(due_date) WHERE deleted_at IS NULL AND due_date IS NOT NULL;
CREATE INDEX idx_todos_created_at ON todos(created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_updated_at ON todos(updated_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_deleted_at ON todos(deleted_at);

-- updated_at自動更新トリガー関数
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- トリガー作成
CREATE TRIGGER update_todos_updated_at
    BEFORE UPDATE ON todos
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- テーブルとカラムにコメントを追加
COMMENT ON TABLE todos IS 'TODOアイテムを管理するテーブル';
COMMENT ON COLUMN todos.id IS '一意識別子（UUID）';
COMMENT ON COLUMN todos.title IS 'TODOのタイトル（1-100文字）';
COMMENT ON COLUMN todos.description IS 'TODOの詳細説明（最大1000文字）';
COMMENT ON COLUMN todos.status IS 'ステータス（TODO/IN_PROGRESS/DONE）';
COMMENT ON COLUMN todos.priority IS '優先度（LOW/MEDIUM/HIGH）';
COMMENT ON COLUMN todos.due_date IS '期限日時';
COMMENT ON COLUMN todos.created_at IS '作成日時';
COMMENT ON COLUMN todos.updated_at IS '更新日時（自動更新）';
COMMENT ON COLUMN todos.deleted_at IS '削除日時（論理削除用）';
