# ドメイン層実装ドキュメント

## 概要

このドキュメントは、TODO管理アプリケーションのドメイン層の実装内容を説明します。
ドメイン層はクリーンアーキテクチャの中核であり、ビジネスロジックとルールを定義します。

## ディレクトリ構成

```
internal/domain/
├── entity/
│   ├── todo.go          # Todoエンティティ
│   ├── todo_test.go     # Todoエンティティのテスト
│   └── errors.go        # ドメインエラー定義
└── repository/
    ├── todo_repository.go       # TodoRepositoryインターフェース
    ├── todo_repository_test.go  # リポジトリテスト
    └── errors.go                # リポジトリエラー定義
```

## エンティティ (Entity)

### Todo エンティティ

**ファイル**: `internal/domain/entity/todo.go`

#### 構造体定義

```go
type Todo struct {
    ID          uuid.UUID      // 一意識別子（UUID）
    Title       string         // タイトル（1-100文字）
    Description *string        // 詳細説明（最大1000文字、任意）
    Status      TodoStatus     // ステータス（TODO/IN_PROGRESS/DONE）
    Priority    TodoPriority   // 優先度（LOW/MEDIUM/HIGH）
    DueDate     *time.Time     // 期限日時（任意）
    CreatedAt   time.Time      // 作成日時
    UpdatedAt   time.Time      // 更新日時
    DeletedAt   gorm.DeletedAt // 削除日時（論理削除）
}
```

#### GORMタグ

- **id**: `type:uuid;primary_key;default:uuid_generate_v4()`
- **title**: `type:varchar(100);not null`
- **description**: `type:text`
- **status**: `type:varchar(20);not null;default:'TODO'`
- **priority**: `type:varchar(10);not null;default:'MEDIUM'`
- **due_date**: `type:timestamptz`
- **created_at**: `type:timestamptz;not null;default:CURRENT_TIMESTAMP`
- **updated_at**: `type:timestamptz;not null;default:CURRENT_TIMESTAMP`
- **deleted_at**: `index`

### 列挙型 (Enum)

#### TodoStatus

```go
type TodoStatus string

const (
    TodoStatusTodo       TodoStatus = "TODO"
    TodoStatusInProgress TodoStatus = "IN_PROGRESS"
    TodoStatusDone       TodoStatus = "DONE"
)
```

**メソッド**:
- `String() string` - 文字列に変換
- `IsValid() bool` - 有効な値かどうかを検証

#### TodoPriority

```go
type TodoPriority string

const (
    TodoPriorityLow    TodoPriority = "LOW"
    TodoPriorityMedium TodoPriority = "MEDIUM"
    TodoPriorityHigh   TodoPriority = "HIGH"
)
```

**メソッド**:
- `String() string` - 文字列に変換
- `IsValid() bool` - 有効な値かどうかを検証
- `PriorityValue() int` - 数値に変換（ソート用: LOW=1, MEDIUM=2, HIGH=3）

### ビジネスロジックメソッド

#### フック

```go
// BeforeCreate はレコード作成前に実行
func (t *Todo) BeforeCreate(tx *gorm.DB) error
```

- IDが未設定の場合はUUIDを自動生成
- ステータスが未設定の場合は`TODO`を設定
- 優先度が未設定の場合は`MEDIUM`を設定

#### 判定メソッド

```go
// IsCompleted はTODOが完了済みかどうかを判定
func (t *Todo) IsCompleted() bool

// IsInProgress はTODOが進行中かどうかを判定
func (t *Todo) IsInProgress() bool

// IsOverdue はTODOが期限切れかどうかを判定
func (t *Todo) IsOverdue() bool

// IsHighPriority はTODOが高優先度かどうかを判定
func (t *Todo) IsHighPriority() bool
```

#### バリデーション

```go
// Validate はTODOエンティティのバリデーションを行う
func (t *Todo) Validate() error
```

**検証項目**:
- ✅ タイトルが空でないこと
- ✅ タイトルが100文字以内であること
- ✅ 説明が1000文字以内であること
- ✅ ステータスが有効な値であること
- ✅ 優先度が有効な値であること

### ドメインエラー

**ファイル**: `internal/domain/entity/errors.go`

```go
var (
    // バリデーションエラー
    ErrTitleRequired       = errors.New("title is required")
    ErrTitleTooLong        = errors.New("title must be 100 characters or less")
    ErrDescriptionTooLong  = errors.New("description must be 1000 characters or less")
    ErrInvalidStatus       = errors.New("invalid status value")
    ErrInvalidPriority     = errors.New("invalid priority value")

    // リソースエラー
    ErrTodoNotFound        = errors.New("todo not found")
    ErrTodoAlreadyExists   = errors.New("todo already exists")
)
```

## リポジトリ (Repository)

### TodoRepository インターフェース

**ファイル**: `internal/domain/repository/todo_repository.go`

#### インターフェース定義

```go
type TodoRepository interface {
    // CRUD操作
    Create(ctx context.Context, todo *entity.Todo) error
    FindByID(ctx context.Context, id uuid.UUID) (*entity.Todo, error)
    FindAll(ctx context.Context, filter *TodoFilter) ([]*entity.Todo, int64, error)
    Update(ctx context.Context, todo *entity.Todo) error
    Delete(ctx context.Context, id uuid.UUID) error
    HardDelete(ctx context.Context, id uuid.UUID) error

    // 統計・集計
    CountByStatus(ctx context.Context) (map[entity.TodoStatus]int64, error)
    CountByPriority(ctx context.Context) (map[entity.TodoPriority]int64, error)

    // 検索
    FindOverdue(ctx context.Context, limit int) ([]*entity.Todo, error)
}
```

#### メソッド詳細

##### Create
```go
Create(ctx context.Context, todo *entity.Todo) error
```
- 新しいTODOを作成
- BeforeCreateフックが自動実行される
- エラー: バリデーションエラー、データベースエラー

##### FindByID
```go
FindByID(ctx context.Context, id uuid.UUID) (*entity.Todo, error)
```
- IDでTODOを取得
- 論理削除されたものは取得しない
- エラー: `ErrTodoNotFound`, データベースエラー

##### FindAll
```go
FindAll(ctx context.Context, filter *TodoFilter) ([]*entity.Todo, int64, error)
```
- フィルタ条件に基づいてTODOを取得
- 戻り値: TODOのスライス、総件数、エラー
- ページネーション、ソート、フィルタリング対応

##### Update
```go
Update(ctx context.Context, todo *entity.Todo) error
```
- TODOを更新
- `updated_at`は自動更新される
- エラー: `ErrTodoNotFound`, バリデーションエラー

##### Delete
```go
Delete(ctx context.Context, id uuid.UUID) error
```
- TODOを論理削除
- `deleted_at`に現在時刻が設定される
- エラー: `ErrTodoNotFound`, データベースエラー

##### HardDelete
```go
HardDelete(ctx context.Context, id uuid.UUID) error
```
- TODOを物理削除（開発・テスト用）
- 完全にデータベースから削除される
- エラー: `ErrTodoNotFound`, データベースエラー

##### CountByStatus
```go
CountByStatus(ctx context.Context) (map[entity.TodoStatus]int64, error)
```
- ステータス別のTODO数を取得
- 戻り値例: `{"TODO": 4, "IN_PROGRESS": 2, "DONE": 2}`

##### CountByPriority
```go
CountByPriority(ctx context.Context) (map[entity.TodoPriority]int64, error)
```
- 優先度別のTODO数を取得
- 戻り値例: `{"LOW": 2, "MEDIUM": 4, "HIGH": 4}`

##### FindOverdue
```go
FindOverdue(ctx context.Context, limit int) ([]*entity.Todo, error)
```
- 期限切れのTODOを取得
- 完了済み（DONE）は含まれない
- 期限が近い順にソート

### TodoFilter

**フィルタ条件の定義**:

```go
type TodoFilter struct {
    // フィルタ条件
    Status   *entity.TodoStatus   // ステータスで絞り込み
    Priority *entity.TodoPriority // 優先度で絞り込み

    // ソート条件
    SortBy    string // "createdAt", "updatedAt", "dueDate", "priority"
    SortOrder string // "asc", "desc"

    // ページネーション
    Limit  int // 取得件数（デフォルト: 20, 最大: 100）
    Offset int // スキップ件数
}
```

**ヘルパーメソッド**:

```go
// NewTodoFilter はデフォルト値を持つフィルタを作成
func NewTodoFilter() *TodoFilter

// Validate はフィルタ条件をバリデーション
func (f *TodoFilter) Validate() error

// SetDefaults はデフォルト値を設定
func (f *TodoFilter) SetDefaults()
```

**デフォルト値**:
- SortBy: `"createdAt"`
- SortOrder: `"desc"`
- Limit: `20`
- Offset: `0`

### リポジトリエラー

**ファイル**: `internal/domain/repository/errors.go`

```go
var (
    // フィルタエラー
    ErrInvalidSortBy    = errors.New("invalid sortBy field")
    ErrInvalidSortOrder = errors.New("invalid sortOrder value, must be 'asc' or 'desc'")
    ErrInvalidLimit     = errors.New("invalid limit value, must be between 0 and 100")
    ErrInvalidOffset    = errors.New("invalid offset value, must be >= 0")

    // データベースエラー
    ErrDatabaseConnection = errors.New("database connection error")
    ErrDatabaseQuery      = errors.New("database query error")
    ErrTransactionFailed  = errors.New("transaction failed")
)
```

## テスト

### エンティティテスト

**ファイル**: `internal/domain/entity/todo_test.go`

**テスト項目** (全10テストケース):
1. ✅ `TestTodoStatus_IsValid` - ステータスのバリデーション
2. ✅ `TestTodoPriority_IsValid` - 優先度のバリデーション
3. ✅ `TestTodoPriority_PriorityValue` - 優先度の数値変換
4. ✅ `TestTodo_IsCompleted` - 完了判定
5. ✅ `TestTodo_IsInProgress` - 進行中判定
6. ✅ `TestTodo_IsOverdue` - 期限切れ判定
7. ✅ `TestTodo_IsHighPriority` - 高優先度判定
8. ✅ `TestTodo_Validate` - エンティティバリデーション
9. ✅ `TestTodo_BeforeCreate` - 作成前フック
10. ✅ `TestTodo_TableName` - テーブル名取得

**実行結果**:
```
=== RUN   TestTodoStatus_IsValid
--- PASS: TestTodoStatus_IsValid (0.00s)
...
PASS
ok      github.com/isurugikeito/todo-app-backend/internal/domain/entity    0.209s
```

### リポジトリテスト

**ファイル**: `internal/domain/repository/todo_repository_test.go`

**テスト項目** (全3テストケース):
1. ✅ `TestNewTodoFilter` - フィルタ生成
2. ✅ `TestTodoFilter_Validate` - フィルタバリデーション（12サブテスト）
3. ✅ `TestTodoFilter_SetDefaults` - デフォルト値設定（6サブテスト）

**実行結果**:
```
=== RUN   TestNewTodoFilter
--- PASS: TestNewTodoFilter (0.00s)
...
PASS
ok      github.com/isurugikeito/todo-app-backend/internal/domain/repository    0.223s
```

### テストカバレッジ

```bash
# カバレッジ測定
go test ./internal/domain/... -cover

# カバレッジレポート生成
go test ./internal/domain/... -coverprofile=coverage.txt
go tool cover -html=coverage.txt -o coverage.html
```

## 使用例

### エンティティの作成

```go
package main

import (
    "github.com/isurugikeito/todo-app-backend/internal/domain/entity"
    "time"
)

func main() {
    // 基本的なTODOの作成
    todo := &entity.Todo{
        Title:    "データベース設計書作成",
        Status:   entity.TodoStatusInProgress,
        Priority: entity.TodoPriorityHigh,
    }

    // バリデーション
    if err := todo.Validate(); err != nil {
        // エラーハンドリング
    }

    // 説明付きTODOの作成
    description := "TODO管理アプリのデータベーススキーマ設計書を作成"
    dueDate := time.Now().Add(24 * time.Hour)

    todoWithDetails := &entity.Todo{
        Title:       "REST API実装",
        Description: &description,
        Status:      entity.TodoStatusTodo,
        Priority:    entity.TodoPriorityHigh,
        DueDate:     &dueDate,
    }
}
```

### フィルタの使用

```go
package main

import (
    "github.com/isurugikeito/todo-app-backend/internal/domain/entity"
    "github.com/isurugikeito/todo-app-backend/internal/domain/repository"
)

func main() {
    // デフォルトフィルタ
    filter := repository.NewTodoFilter()

    // ステータスで絞り込み
    status := entity.TodoStatusTodo
    filter.Status = &status

    // 優先度で絞り込み
    priority := entity.TodoPriorityHigh
    filter.Priority = &priority

    // ソート設定
    filter.SortBy = "dueDate"
    filter.SortOrder = "asc"

    // ページネーション設定
    filter.Limit = 10
    filter.Offset = 0

    // バリデーション
    if err := filter.Validate(); err != nil {
        // エラーハンドリング
    }
}
```

## 設計原則

### ドメイン駆動設計 (DDD)

1. **エンティティの独立性**
   - ドメインロジックは外部に依存しない
   - データベース、フレームワークから独立

2. **バリデーションの集約**
   - ビジネスルールはエンティティに集約
   - データ整合性を保証

3. **リポジトリパターン**
   - データアクセスを抽象化
   - インターフェースでインフラ層と分離

### クリーンアーキテクチャ

```
┌─────────────────────────────────┐
│   Presentation Layer (REST/     │
│   GraphQL/gRPC Handlers)        │
└──────────────┬──────────────────┘
               │ depends on
┌──────────────▼──────────────────┐
│   Use Case Layer                │
│   (Business Logic)              │
└──────────────┬──────────────────┘
               │ depends on
┌──────────────▼──────────────────┐
│   Domain Layer ◄────────────────┤ ← このレイヤー
│   (Entities, Repository IF)     │
└──────────────┬──────────────────┘
               │ implemented by
┌──────────────▼──────────────────┐
│   Infrastructure Layer          │
│   (GORM, PostgreSQL)            │
└─────────────────────────────────┘
```

## まとめ

### 実装完了

✅ **エンティティ**
- Todoエンティティ（9フィールド）
- TodoStatus列挙型（3値）
- TodoPriority列挙型（3値）
- ビジネスロジックメソッド（7個）
- ドメインエラー（7個）

✅ **リポジトリ**
- TodoRepositoryインターフェース（10メソッド）
- TodoFilter（フィルタ・ソート・ページネーション）
- リポジトリエラー（7個）

✅ **テスト**
- エンティティテスト（10テストケース）
- リポジトリテスト（3テストケース、18サブテスト）
- すべてのテストPASS

### 次のステップ

ドメイン層の実装が完了したので、次は以下を実装できます:

1. **インフラ層の実装**
   - データベース接続設定
   - TodoRepositoryの実装（GORM）
   - トランザクション管理

2. **ユースケース層の実装**
   - TodoUseCaseインターフェース
   - ビジネスロジックの実装
   - エラーハンドリング

3. **共通パッケージの実装**
   - エラーハンドリング（pkg/errors）
   - ロギング（pkg/logger with Zap）
   - バリデーション（pkg/validator）

## 参考リンク

- [要件定義書](./requirements.md)
- [データベーススキーマ設計書](./database-schema.md)
- [マイグレーションガイド](./migration-guide.md)
