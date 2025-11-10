# データベーススキーマ設計書

## 1. 概要

TODO管理アプリケーションのデータベーススキーマ設計です。
PostgreSQL 15を使用し、GORMによるORM実装を想定しています。

### 設計方針
- **正規化**: 第3正規形まで正規化
- **パフォーマンス**: 適切なインデックス設計
- **拡張性**: 将来的な機能追加を考慮
- **データ整合性**: 制約による厳格なデータ管理
- **タイムゾーン**: すべての日時はUTC保存、アプリケーション層でタイムゾーン変換

## 2. テーブル定義

### 2.1 todos テーブル

TODOアイテムを管理する中心的なテーブル。

#### テーブル構造

| カラム名 | データ型 | NULL | デフォルト | 説明 |
|---------|---------|------|-----------|------|
| id | UUID | NOT NULL | uuid_generate_v4() | 主キー（自動生成） |
| title | VARCHAR(100) | NOT NULL | - | TODOのタイトル |
| description | TEXT | NULL | NULL | TODOの詳細説明（最大1000文字） |
| status | VARCHAR(20) | NOT NULL | 'TODO' | ステータス（TODO/IN_PROGRESS/DONE） |
| priority | VARCHAR(10) | NOT NULL | 'MEDIUM' | 優先度（LOW/MEDIUM/HIGH） |
| due_date | TIMESTAMPTZ | NULL | NULL | 期限日時（タイムゾーン付き） |
| created_at | TIMESTAMPTZ | NOT NULL | CURRENT_TIMESTAMP | 作成日時 |
| updated_at | TIMESTAMPTZ | NOT NULL | CURRENT_TIMESTAMP | 更新日時 |
| deleted_at | TIMESTAMPTZ | NULL | NULL | 削除日時（論理削除用） |

#### 制約

**主キー制約**
```sql
PRIMARY KEY (id)
```

**CHECK制約**
```sql
-- タイトルは空文字列不可
CONSTRAINT chk_title_not_empty CHECK (LENGTH(TRIM(title)) > 0)

-- タイトルは100文字以内
CONSTRAINT chk_title_length CHECK (LENGTH(title) <= 100)

-- 説明は1000文字以内
CONSTRAINT chk_description_length CHECK (description IS NULL OR LENGTH(description) <= 1000)

-- ステータスは定義された値のみ
CONSTRAINT chk_status_values CHECK (status IN ('TODO', 'IN_PROGRESS', 'DONE'))

-- 優先度は定義された値のみ
CONSTRAINT chk_priority_values CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH'))

-- 期限日時は作成日時以降
CONSTRAINT chk_due_date_after_created CHECK (due_date IS NULL OR due_date >= created_at)
```

**NOT NULL制約**
- id: 主キーのため必須
- title: タイトルは必須
- status: デフォルト値あり、必須
- priority: デフォルト値あり、必須
- created_at: 自動設定、必須
- updated_at: 自動設定、必須

#### インデックス

```sql
-- 主キーインデックス（自動作成）
CREATE UNIQUE INDEX idx_todos_pkey ON todos(id);

-- ステータスでの絞り込み用（頻繁に使用）
CREATE INDEX idx_todos_status ON todos(status) WHERE deleted_at IS NULL;

-- 優先度での絞り込み用
CREATE INDEX idx_todos_priority ON todos(priority) WHERE deleted_at IS NULL;

-- ステータス + 優先度の複合検索用
CREATE INDEX idx_todos_status_priority ON todos(status, priority) WHERE deleted_at IS NULL;

-- 期限日時でのソート用
CREATE INDEX idx_todos_due_date ON todos(due_date) WHERE deleted_at IS NULL AND due_date IS NOT NULL;

-- 作成日時でのソート用
CREATE INDEX idx_todos_created_at ON todos(created_at DESC) WHERE deleted_at IS NULL;

-- 更新日時でのソート用
CREATE INDEX idx_todos_updated_at ON todos(updated_at DESC) WHERE deleted_at IS NULL;

-- 論理削除用（削除されていないレコードのみ）
CREATE INDEX idx_todos_deleted_at ON todos(deleted_at);
```

#### インデックス設計の根拠

1. **status インデックス**:
   - ステータスでの絞り込みは最も頻繁に使用される
   - WHERE deleted_at IS NULL で論理削除されたレコードを除外

2. **複合インデックス (status, priority)**:
   - ステータスと優先度の同時検索に最適化
   - 例: "進行中の高優先度タスク"

3. **due_date インデックス**:
   - 期限切れタスクの検索に使用
   - 期限順ソートに使用
   - NULL値を除外して効率化

4. **created_at / updated_at インデックス**:
   - 一覧取得時のデフォルトソート
   - DESC（降順）で作成し、新しいものから取得

## 3. 列挙型（Enum）定義

### 3.1 Status（ステータス）

| 値 | 説明 | 優先順位 |
|----|------|---------|
| TODO | 未着手 | 1 |
| IN_PROGRESS | 進行中 | 2 |
| DONE | 完了 | 3 |

**使用箇所**: todos.status

**ビジネスルール**:
- デフォルトは `TODO`
- `TODO` → `IN_PROGRESS` → `DONE` の順に進む
- 巻き戻しも可能（例: DONE → IN_PROGRESS）

### 3.2 Priority（優先度）

| 値 | 説明 | 数値 | 色（UI参考） |
|----|------|------|-------------|
| LOW | 低 | 1 | Green |
| MEDIUM | 中 | 2 | Yellow |
| HIGH | 高 | 3 | Red |

**使用箇所**: todos.priority

**ビジネスルール**:
- デフォルトは `MEDIUM`
- ソート時は HIGH → MEDIUM → LOW の順

## 4. GORM構造体マッピング

### 4.1 Todo構造体

```go
// internal/domain/entity/todo.go
package entity

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

// TodoStatus はTODOのステータスを表す型
type TodoStatus string

const (
    TodoStatusTodo       TodoStatus = "TODO"
    TodoStatusInProgress TodoStatus = "IN_PROGRESS"
    TodoStatusDone       TodoStatus = "DONE"
)

// TodoPriority はTODOの優先度を表す型
type TodoPriority string

const (
    TodoPriorityLow    TodoPriority = "LOW"
    TodoPriorityMedium TodoPriority = "MEDIUM"
    TodoPriorityHigh   TodoPriority = "HIGH"
)

// Todo はTODOエンティティを表す
type Todo struct {
    ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
    Title       string         `gorm:"type:varchar(100);not null" json:"title"`
    Description *string        `gorm:"type:text" json:"description"`
    Status      TodoStatus     `gorm:"type:varchar(20);not null;default:'TODO'" json:"status"`
    Priority    TodoPriority   `gorm:"type:varchar(10);not null;default:'MEDIUM'" json:"priority"`
    DueDate     *time.Time     `gorm:"type:timestamptz" json:"dueDate"`
    CreatedAt   time.Time      `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"createdAt"`
    UpdatedAt   time.Time      `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"updatedAt"`
    DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName はテーブル名を指定
func (Todo) TableName() string {
    return "todos"
}

// BeforeCreate はレコード作成前に実行されるフック
func (t *Todo) BeforeCreate(tx *gorm.DB) error {
    if t.ID == uuid.Nil {
        t.ID = uuid.New()
    }
    return nil
}
```

### 4.2 フィールドマッピング対応表

| Goフィールド | データベースカラム | GORMタグ |
|------------|------------------|---------|
| ID | id | `gorm:"type:uuid;primary_key"` |
| Title | title | `gorm:"type:varchar(100);not null"` |
| Description | description | `gorm:"type:text"` |
| Status | status | `gorm:"type:varchar(20);not null;default:'TODO'"` |
| Priority | priority | `gorm:"type:varchar(10);not null;default:'MEDIUM'"` |
| DueDate | due_date | `gorm:"type:timestamptz"` |
| CreatedAt | created_at | `gorm:"type:timestamptz;not null"` |
| UpdatedAt | updated_at | `gorm:"type:timestamptz;not null"` |
| DeletedAt | deleted_at | `gorm:"index"` |

## 5. マイグレーション戦略

### 5.1 初期マイグレーション

**ファイル**: `db/migrations/000001_create_todos_table.up.sql`

```sql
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
    CONSTRAINT chk_priority_values CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH')),
    CONSTRAINT chk_due_date_after_created CHECK (due_date IS NULL OR due_date >= created_at)
);

-- インデックス作成
CREATE INDEX idx_todos_status ON todos(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_priority ON todos(priority) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_status_priority ON todos(status, priority) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_due_date ON todos(due_date) WHERE deleted_at IS NULL AND due_date IS NOT NULL;
CREATE INDEX idx_todos_created_at ON todos(created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_updated_at ON todos(updated_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_deleted_at ON todos(deleted_at);

-- updated_at自動更新トリガー
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_todos_updated_at
    BEFORE UPDATE ON todos
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- コメント追加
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
```

**ファイル**: `db/migrations/000001_create_todos_table.down.sql`

```sql
-- トリガー削除
DROP TRIGGER IF EXISTS update_todos_updated_at ON todos;
DROP FUNCTION IF EXISTS update_updated_at_column();

-- テーブル削除
DROP TABLE IF EXISTS todos;

-- 拡張削除（他のテーブルで使用していない場合のみ）
-- DROP EXTENSION IF EXISTS "uuid-ossp";
```

### 5.2 マイグレーション実行

```bash
# マイグレーション作成
make migrate-create name=create_todos_table

# マイグレーション実行
make migrate-up

# マイグレーションロールバック
make migrate-down

# マイグレーションバージョン確認
make migrate-version
```

## 6. クエリパターン

### 6.1 よく使用されるクエリ

#### 全件取得（ページネーション）
```sql
SELECT * FROM todos
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT 20 OFFSET 0;
```

#### ステータスで絞り込み
```sql
SELECT * FROM todos
WHERE status = 'IN_PROGRESS' AND deleted_at IS NULL
ORDER BY priority DESC, created_at DESC;
```

#### 期限切れタスク取得
```sql
SELECT * FROM todos
WHERE due_date < CURRENT_TIMESTAMP
  AND status != 'DONE'
  AND deleted_at IS NULL
ORDER BY due_date ASC;
```

#### 統計情報取得
```sql
SELECT
    status,
    priority,
    COUNT(*) as count
FROM todos
WHERE deleted_at IS NULL
GROUP BY status, priority
ORDER BY status, priority;
```

### 6.2 パフォーマンス考慮事項

1. **WHERE deleted_at IS NULL**:
   - 論理削除を使用するため、すべてのクエリに含める
   - GORMのデフォルトスコープで自動適用

2. **インデックス活用**:
   - status, priorityでの検索は高速
   - 日時ソートもインデックスで最適化済み

3. **COUNT(*) の最適化**:
   - 大量データでのカウントは遅い
   - キャッシュ戦略を検討（将来的に）

## 7. データサンプル

### 7.1 初期データ（開発/テスト用）

```sql
INSERT INTO todos (title, description, status, priority, due_date) VALUES
('プロジェクトキックオフミーティング', 'チーム全体で今期の目標を共有', 'DONE', 'HIGH', '2025-10-25 10:00:00+09'),
('データベース設計書作成', 'TODO管理アプリのスキーマ設計', 'DONE', 'HIGH', '2025-10-30 18:00:00+09'),
('REST API実装', 'Echo + GORMでCRUD APIを実装', 'IN_PROGRESS', 'HIGH', '2025-11-05 23:59:59+09'),
('GraphQL API実装', 'gqlgenでGraphQL APIを実装', 'TODO', 'MEDIUM', '2025-11-10 23:59:59+09'),
('gRPC API実装', 'Protocol BuffersとgRPCで実装', 'TODO', 'MEDIUM', '2025-11-15 23:59:59+09'),
('単体テスト作成', 'テストカバレッジ80%以上', 'TODO', 'MEDIUM', NULL),
('API比較記事執筆', 'REST vs GraphQL vs gRPC', 'TODO', 'LOW', NULL);
```

## 8. 将来的な拡張案

### 8.1 Phase 2: ユーザー認証

```sql
-- usersテーブル追加
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

-- todosテーブルにuser_id追加
ALTER TABLE todos ADD COLUMN user_id UUID REFERENCES users(id);
CREATE INDEX idx_todos_user_id ON todos(user_id) WHERE deleted_at IS NULL;
```

### 8.2 Phase 3: タグ機能

```sql
-- tagsテーブル
CREATE TABLE tags (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(50) NOT NULL UNIQUE,
    color VARCHAR(7),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- todo_tagsテーブル（中間テーブル）
CREATE TABLE todo_tags (
    todo_id UUID REFERENCES todos(id) ON DELETE CASCADE,
    tag_id UUID REFERENCES tags(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (todo_id, tag_id)
);
```

### 8.3 Phase 4: コメント機能

```sql
-- commentsテーブル
CREATE TABLE comments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    todo_id UUID NOT NULL REFERENCES todos(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    content TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_comments_todo_id ON comments(todo_id) WHERE deleted_at IS NULL;
```

## 9. まとめ

### 設計のポイント

✅ **シンプルで拡張可能**: 現在の要件を満たしつつ、将来の拡張に対応
✅ **パフォーマンス最適化**: 適切なインデックス設計
✅ **データ整合性**: CHECK制約による厳格なバリデーション
✅ **GORM互換**: ORMとの親和性を考慮
✅ **論理削除対応**: deleted_atによるソフトデリート
✅ **タイムゾーン対応**: TIMESTAMPTZ使用

### 次のステップ

1. ✅ データベーススキーマ設計完了
2. ⏭️ マイグレーションファイル作成
3. ⏭️ GORM構造体実装
4. ⏭️ リポジトリ実装
