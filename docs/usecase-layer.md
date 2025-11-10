# ユースケース層の実装

## 概要

このドキュメントは、TODO管理アプリケーションのユースケース層の実装について説明します。ユースケース層は、ビジネスロジックのオーケストレーション、ドメインエンティティとDTOの変換、トランザクション境界の管理を担当します。

## ディレクトリ構成

```
internal/usecase/
├── dto/
│   └── todo_dto.go              # データ転送オブジェクト（DTO）
├── todo_usecase.go              # ユースケースインターフェース
├── todo_usecase_impl.go         # ユースケース実装
└── todo_usecase_impl_test.go   # ユースケーステスト
```

## アーキテクチャ上の役割

ユースケース層は、クリーンアーキテクチャにおいて以下の責務を持ちます：

### 責務

1. **ビジネスロジックのオーケストレーション**
   - 複数のリポジトリやドメインサービスを協調させる
   - ビジネスルールを適用する
   - トランザクション境界を定義する

2. **データ変換**
   - 外部レイヤー（API）からのDTOをドメインエンティティに変換
   - ドメインエンティティをDTOに変換してレスポンス

3. **バリデーション**
   - 入力データの妥当性チェック
   - ドメインルールの適用

4. **エラーハンドリング**
   - ドメインエラーをユースケースレベルのエラーに変換
   - エラーメッセージの構築

### 依存関係の方向

```
Interface Layer (REST/GraphQL/gRPC)
        ↓ (DTOを使用)
    Usecase Layer
        ↓ (Entity/Repositoryを使用)
    Domain Layer
        ↓
Infrastructure Layer
```

ユースケース層は、ドメイン層に依存しますが、インフラ層には依存しません（依存性逆転の原則）。

## コンポーネント詳細

### 1. DTO（Data Transfer Object）

#### dto/todo_dto.go

APIレイヤーとユースケース層の間でデータをやり取りするためのオブジェクトを定義します。

**主なDTO：**

#### CreateTodoInput

TODO作成時のリクエストDTO

```go
type CreateTodoInput struct {
    Title       string                `json:"title" validate:"required,min=1,max=100"`
    Description *string               `json:"description" validate:"omitempty,max=1000"`
    Status      *entity.TodoStatus    `json:"status" validate:"omitempty,oneof=TODO IN_PROGRESS DONE"`
    Priority    *entity.TodoPriority  `json:"priority" validate:"omitempty,oneof=LOW MEDIUM HIGH"`
    DueDate     *time.Time            `json:"due_date"`
}
```

- Titleは必須、1〜100文字
- Description、Status、Priorityはオプション
- バリデーションタグは、API層でgo-playground/validatorを使用するため

#### UpdateTodoInput

TODO更新時のリクエストDTO

```go
type UpdateTodoInput struct {
    Title       *string               `json:"title" validate:"omitempty,min=1,max=100"`
    Description *string               `json:"description" validate:"omitempty,max=1000"`
    Status      *entity.TodoStatus    `json:"status" validate:"omitempty,oneof=TODO IN_PROGRESS DONE"`
    Priority    *entity.TodoPriority  `json:"priority" validate:"omitempty,oneof=LOW MEDIUM HIGH"`
    DueDate     *time.Time            `json:"due_date"`
}
```

- 全てのフィールドがオプション（部分更新対応）
- 指定されたフィールドのみ更新される

#### TodoOutput

TODOレスポンスDTO

```go
type TodoOutput struct {
    ID          uuid.UUID             `json:"id"`
    Title       string                `json:"title"`
    Description *string               `json:"description"`
    Status      entity.TodoStatus     `json:"status"`
    Priority    entity.TodoPriority   `json:"priority"`
    DueDate     *time.Time            `json:"due_date"`
    CreatedAt   time.Time             `json:"created_at"`
    UpdatedAt   time.Time             `json:"updated_at"`
}
```

#### TodoListOutput

TODO一覧レスポンスDTO

```go
type TodoListOutput struct {
    Items      []*TodoOutput `json:"items"`
    Total      int64         `json:"total"`
    Page       int           `json:"page"`
    PageSize   int           `json:"page_size"`
    TotalPages int           `json:"total_pages"`
}
```

- ページネーション情報を含む
- フロントエンドでのページング実装を容易にする

#### ListTodosQuery

TODO一覧取得のクエリパラメータDTO

```go
type ListTodosQuery struct {
    Status    *entity.TodoStatus    `json:"status" validate:"omitempty,oneof=TODO IN_PROGRESS DONE"`
    Priority  *entity.TodoPriority  `json:"priority" validate:"omitempty,oneof=LOW MEDIUM HIGH"`
    SortBy    string                `json:"sort_by" validate:"omitempty,oneof=createdAt updatedAt dueDate priority"`
    SortOrder string                `json:"sort_order" validate:"omitempty,oneof=asc desc"`
    Page      int                   `json:"page" validate:"omitempty,min=1"`
    PageSize  int                   `json:"page_size" validate:"omitempty,min=1,max=100"`
}
```

#### TodoStatsOutput

TODO統計情報レスポンスDTO

```go
type TodoStatsOutput struct {
    TotalCount       int64                              `json:"total_count"`
    CountByStatus    map[entity.TodoStatus]int64        `json:"count_by_status"`
    CountByPriority  map[entity.TodoPriority]int64      `json:"count_by_priority"`
    OverdueCount     int64                              `json:"overdue_count"`
}
```

**変換メソッド：**

```go
// DTOからエンティティへ
func (i *CreateTodoInput) ToEntity() *entity.Todo

// 更新内容をエンティティに適用
func (i *UpdateTodoInput) ApplyTo(todo *entity.Todo)

// エンティティからDTOへ
func FromEntity(todo *entity.Todo) *TodoOutput
func FromEntities(todos []*entity.Todo) []*TodoOutput
```

### 2. ユースケースインターフェース

#### todo_usecase.go

ユースケースの振る舞いを定義するインターフェースです。

```go
type TodoUsecase interface {
    // CreateTodo は新しいTODOを作成
    CreateTodo(ctx context.Context, input *dto.CreateTodoInput) (*dto.TodoOutput, error)

    // GetTodo はIDでTODOを取得
    GetTodo(ctx context.Context, id uuid.UUID) (*dto.TodoOutput, error)

    // ListTodos はTODO一覧を取得
    ListTodos(ctx context.Context, query *dto.ListTodosQuery) (*dto.TodoListOutput, error)

    // UpdateTodo はTODOを更新
    UpdateTodo(ctx context.Context, id uuid.UUID, input *dto.UpdateTodoInput) (*dto.TodoOutput, error)

    // DeleteTodo はTODOを削除（論理削除）
    DeleteTodo(ctx context.Context, id uuid.UUID) error

    // GetTodoStats はTODO統計情報を取得
    GetTodoStats(ctx context.Context) (*dto.TodoStatsOutput, error)

    // GetOverdueTodos は期限切れのTODOを取得
    GetOverdueTodos(ctx context.Context, limit int) ([]*dto.TodoOutput, error)
}
```

**インターフェースの利点：**

- テスタビリティ（モックの作成が容易）
- 実装の切り替えが可能
- 依存性の注入が容易

### 3. ユースケース実装

#### todo_usecase_impl.go

`TodoUsecase`インターフェースの実装です。

**構造体：**

```go
type todoUsecaseImpl struct {
    todoRepo repository.TodoRepository
}
```

**コンストラクタ：**

```go
func NewTodoUsecase(todoRepo repository.TodoRepository) TodoUsecase {
    return &todoUsecaseImpl{
        todoRepo: todoRepo,
    }
}
```

**メソッド詳細：**

#### CreateTodo

新しいTODOを作成します。

```go
func (u *todoUsecaseImpl) CreateTodo(ctx context.Context, input *dto.CreateTodoInput) (*dto.TodoOutput, error)
```

**処理フロー：**

1. DTOをドメインエンティティに変換
2. ドメインバリデーション実行
3. リポジトリで保存
4. エンティティをDTOに変換して返却

**エラーケース：**

- バリデーションエラー（タイトルが空など）
- リポジトリエラー（DB接続エラーなど）

#### GetTodo

IDでTODOを取得します。

```go
func (u *todoUsecaseImpl) GetTodo(ctx context.Context, id uuid.UUID) (*dto.TodoOutput, error)
```

**処理フロー：**

1. リポジトリからTODOを取得
2. エンティティをDTOに変換して返却

**エラーケース：**

- TODOが見つからない（`ErrTodoNotFound`）

#### ListTodos

条件に合うTODO一覧を取得します。

```go
func (u *todoUsecaseImpl) ListTodos(ctx context.Context, query *dto.ListTodosQuery) (*dto.TodoListOutput, error)
```

**処理フロー：**

1. クエリパラメータをリポジトリフィルターに変換
2. フィルターのデフォルト値設定とバリデーション
3. リポジトリからデータ取得
4. ページ情報を計算
5. DTOに変換して返却

**ページネーション計算：**

```go
page := (filter.Offset / filter.Limit) + 1
totalPages := int(math.Ceil(float64(total) / float64(filter.Limit)))
```

#### UpdateTodo

既存のTODOを更新します。

```go
func (u *todoUsecaseImpl) UpdateTodo(ctx context.Context, id uuid.UUID, input *dto.UpdateTodoInput) (*dto.TodoOutput, error)
```

**処理フロー：**

1. 既存のTODOを取得
2. 更新内容を適用（部分更新対応）
3. ドメインバリデーション実行
4. リポジトリで更新
5. エンティティをDTOに変換して返却

**エラーケース：**

- TODOが見つからない
- バリデーションエラー
- 更新失敗

#### DeleteTodo

TODOを論理削除します。

```go
func (u *todoUsecaseImpl) DeleteTodo(ctx context.Context, id uuid.UUID) error
```

**処理フロー：**

1. 存在確認（削除前にTODOを取得）
2. リポジトリで論理削除

**エラーケース：**

- TODOが見つからない
- 削除失敗

#### GetTodoStats

TODO統計情報を取得します。

```go
func (u *todoUsecaseImpl) GetTodoStats(ctx context.Context) (*dto.TodoStatsOutput, error)
```

**処理フロー：**

1. ステータス別集計を取得
2. 優先度別集計を取得
3. 期限切れTODOを取得
4. 総数を計算
5. 統計情報DTOを作成して返却

#### GetOverdueTodos

期限切れのTODOを取得します。

```go
func (u *todoUsecaseImpl) GetOverdueTodos(ctx context.Context, limit int) ([]*dto.TodoOutput, error)
```

**処理フロー：**

1. limit値のバリデーション（0以下ならデフォルト値、最大値を超えたら最大値）
2. リポジトリから期限切れTODOを取得
3. DTOに変換して返却

## テスト

### ユニットテスト

#### todo_usecase_impl_test.go

モックリポジトリを使用したユニットテストを実装しています。

**モック実装：**

`testify/mock`を使用してリポジトリをモック化：

```go
type MockTodoRepository struct {
    mock.Mock
}

func (m *MockTodoRepository) Create(ctx context.Context, todo *entity.Todo) error {
    args := m.Called(ctx, todo)
    // モック時にIDを設定
    if args.Error(0) == nil {
        todo.ID = uuid.New()
        todo.CreatedAt = time.Now().UTC()
        todo.UpdatedAt = time.Now().UTC()
    }
    return args.Error(0)
}
```

**テストケース：**

| テスト | サブテスト | 説明 |
|--------|-----------|------|
| `TestTodoUsecaseImpl_CreateTodo` | success | 正常なTODO作成 |
| | validation error - empty title | タイトル空でバリデーションエラー |
| | repository error | リポジトリエラー |
| `TestTodoUsecaseImpl_GetTodo` | success | 正常なTODO取得 |
| | not found | TODOが見つからない |
| `TestTodoUsecaseImpl_ListTodos` | success with default query | デフォルトクエリで一覧取得 |
| | success with filters | フィルター付きで一覧取得 |
| | success with pagination | ページネーション付きで一覧取得 |
| `TestTodoUsecaseImpl_UpdateTodo` | success | 正常なTODO更新 |
| | not found | TODOが見つからない |
| | validation error after update | 更新後のバリデーションエラー |
| `TestTodoUsecaseImpl_DeleteTodo` | success | 正常な削除 |
| | not found | TODOが見つからない |
| `TestTodoUsecaseImpl_GetTodoStats` | success | 統計情報取得 |
| `TestTodoUsecaseImpl_GetOverdueTodos` | success | 期限切れTODO取得 |
| | with default limit | デフォルト制限値 |
| | with max limit exceeded | 最大値超過時 |

**実行方法：**

```bash
go test ./internal/usecase/... -v
```

**テスト実行結果：**

```
=== RUN   TestTodoUsecaseImpl_CreateTodo
=== RUN   TestTodoUsecaseImpl_CreateTodo/success
=== RUN   TestTodoUsecaseImpl_CreateTodo/validation_error_-_empty_title
=== RUN   TestTodoUsecaseImpl_CreateTodo/repository_error
--- PASS: TestTodoUsecaseImpl_CreateTodo (0.00s)
    --- PASS: TestTodoUsecaseImpl_CreateTodo/success (0.00s)
    --- PASS: TestTodoUsecaseImpl_CreateTodo/validation_error_-_empty_title (0.00s)
    --- PASS: TestTodoUsecaseImpl_CreateTodo/repository_error (0.00s)

... (全17テストケース、全てパス)

PASS
ok  	github.com/isurugikeito/todo-app-backend/internal/usecase	0.289s
```

## 使用例

### 基本的な使用フロー

```go
// 1. リポジトリの準備
db, _ := database.NewConnection(cfg)
todoRepo := persistence.NewTodoRepository(db)

// 2. ユースケースの作成
todoUsecase := usecase.NewTodoUsecase(todoRepo)

// 3. TODO作成
ctx := context.Background()
input := &dto.CreateTodoInput{
    Title:       "新しいタスク",
    Description: ptrString("詳細説明"),
    Priority:    ptrPriority(entity.TodoPriorityHigh),
}
output, err := todoUsecase.CreateTodo(ctx, input)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Created TODO: %s (ID: %s)\n", output.Title, output.ID)

// 4. TODO一覧取得
query := &dto.ListTodosQuery{
    Status:    ptrStatus(entity.TodoStatusTodo),
    Page:      1,
    PageSize:  20,
    SortBy:    "createdAt",
    SortOrder: "desc",
}
listOutput, err := todoUsecase.ListTodos(ctx, query)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Found %d todos (Total: %d)\n", len(listOutput.Items), listOutput.Total)

// 5. TODO更新
updateInput := &dto.UpdateTodoInput{
    Status: ptrStatus(entity.TodoStatusInProgress),
}
updated, err := todoUsecase.UpdateTodo(ctx, output.ID, updateInput)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Updated TODO status to: %s\n", updated.Status)

// 6. 統計情報取得
stats, err := todoUsecase.GetTodoStats(ctx)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Total: %d, Overdue: %d\n", stats.TotalCount, stats.OverdueCount)

// 7. TODO削除
if err := todoUsecase.DeleteTodo(ctx, output.ID); err != nil {
    log.Fatal(err)
}
fmt.Println("TODO deleted successfully")
```

### REST APIハンドラーでの使用例

```go
// Echo handler
func (h *TodoHandler) CreateTodo(c echo.Context) error {
    var input dto.CreateTodoInput
    if err := c.Bind(&input); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{
            "error": "Invalid request body",
        })
    }

    // バリデーション
    if err := c.Validate(&input); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{
            "error": err.Error(),
        })
    }

    // ユースケース実行
    output, err := h.todoUsecase.CreateTodo(c.Request().Context(), &input)
    if err != nil {
        // エラーハンドリング
        if errors.Is(err, entity.ErrTitleRequired) {
            return c.JSON(http.StatusBadRequest, map[string]string{
                "error": err.Error(),
            })
        }
        return c.JSON(http.StatusInternalServerError, map[string]string{
            "error": "Internal server error",
        })
    }

    return c.JSON(http.StatusCreated, output)
}
```

## ベストプラクティス

### 1. 単一責任の原則

各ユースケースメソッドは、1つの明確な責務を持つべきです。

```go
// Good: 明確な責務
func (u *todoUsecaseImpl) CreateTodo(...)
func (u *todoUsecaseImpl) UpdateTodo(...)

// Bad: 複数の責務を持つ
func (u *todoUsecaseImpl) CreateOrUpdateTodo(...)
```

### 2. ドメインロジックはドメイン層に

ビジネスルールはドメインエンティティに実装し、ユースケース層ではオーケストレーションに集中します。

```go
// Good: ドメインエンティティのメソッドを使用
if todo.IsOverdue() {
    // 期限切れの処理
}

// Bad: ユースケース層でビジネスロジックを実装
if todo.DueDate != nil && todo.DueDate.Before(time.Now()) {
    // 期限切れの処理
}
```

### 3. エラーハンドリング

ドメインエラーをラップして、適切なコンテキストを追加します。

```go
if err := u.todoRepo.Create(ctx, todo); err != nil {
    return nil, fmt.Errorf("failed to create todo: %w", err)
}
```

### 4. バリデーション

入力データとドメインエンティティの両方でバリデーションを行います。

```go
// DTOのバリデーション（API層で実施）
validate:"required,min=1,max=100"

// ドメインエンティティのバリデーション
if err := todo.Validate(); err != nil {
    return nil, fmt.Errorf("validation failed: %w", err)
}
```

## まとめ

ユースケース層の実装により、以下が実現されました：

✅ ビジネスロジックのオーケストレーション
✅ ドメイン層とAPI層の明確な分離
✅ DTOによる型安全なデータ転送
✅ ページネーションと統計情報の提供
✅ 包括的なユニットテスト（全17テストケース、全てパス）
✅ モックを使用したテスタビリティ
✅ 依存性逆転の原則の適用

次のステップとして、以下の実装が可能です：

1. **共通パッケージの実装** - エラーハンドリング、ロギング、バリデーション
2. **REST API層の実装** - Echoハンドラー、ルーティング、Swagger
3. **GraphQL API層の実装** - gqlgenスキーマ、リゾルバ
4. **gRPC API層の実装** - Protocol Buffers、サービス実装
