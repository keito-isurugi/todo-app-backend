# ドメイン層定数一覧

## 概要

このドキュメントは、ドメイン層で定義されている定数をまとめたものです。
これらの定数は、バリデーション、フィルタリング、ページネーションなどで使用されます。

**重要**: これらの定数は、プレゼンテーション層（REST/GraphQL/gRPC）のリクエストバリデーションでも使用します。

## エンティティ定数

### バリデーション定数

**ファイル**: `internal/domain/entity/todo.go`

```go
const (
    // TodoTitleMinLength はタイトルの最小文字数
    TodoTitleMinLength = 1

    // TodoTitleMaxLength はタイトルの最大文字数
    TodoTitleMaxLength = 100

    // TodoDescriptionMaxLength は説明の最大文字数
    TodoDescriptionMaxLength = 1000
)
```

#### 使用例

```go
// エンティティのバリデーション
if len(todo.Title) < entity.TodoTitleMinLength {
    return entity.ErrTitleRequired
}
if len(todo.Title) > entity.TodoTitleMaxLength {
    return entity.ErrTitleTooLong
}

// RESTリクエストのバリデーション（go-playground/validator）
type CreateTodoRequest struct {
    Title       string `json:"title" validate:"required,min=1,max=100"`
    Description string `json:"description" validate:"omitempty,max=1000"`
}
```

### ステータス定数

```go
type TodoStatus string

const (
    TodoStatusTodo       TodoStatus = "TODO"
    TodoStatusInProgress TodoStatus = "IN_PROGRESS"
    TodoStatusDone       TodoStatus = "DONE"
)
```

#### 使用例

```go
// エンティティ作成時
todo := &entity.Todo{
    Title:  "新しいタスク",
    Status: entity.TodoStatusTodo,
}

// ステータス判定
if todo.Status == entity.TodoStatusDone {
    // 完了処理
}
```

### 優先度定数

```go
type TodoPriority string

const (
    TodoPriorityLow    TodoPriority = "LOW"
    TodoPriorityMedium TodoPriority = "MEDIUM"
    TodoPriorityHigh   TodoPriority = "HIGH"
)
```

#### 使用例

```go
// エンティティ作成時
todo := &entity.Todo{
    Title:    "緊急タスク",
    Priority: entity.TodoPriorityHigh,
}

// 優先度判定
if todo.Priority == entity.TodoPriorityHigh {
    // 高優先度処理
}

// ソート用の数値取得
priorityValue := todo.Priority.PriorityValue() // 3
```

## リポジトリ定数

### ページネーション定数

**ファイル**: `internal/domain/repository/todo_repository.go`

```go
const (
    // DefaultPageSize はデフォルトのページサイズ
    DefaultPageSize = 20

    // MaxPageSize は最大ページサイズ
    MaxPageSize = 100

    // DefaultSortBy はデフォルトのソート項目
    DefaultSortBy = "createdAt"

    // DefaultSortOrder はデフォルトのソート順
    DefaultSortOrder = "desc"
)
```

#### 使用例

```go
// フィルタ作成時
filter := &repository.TodoFilter{
    Limit:     repository.DefaultPageSize,
    Offset:    0,
    SortBy:    repository.DefaultSortBy,
    SortOrder: repository.DefaultSortOrder,
}

// リクエストパラメータのバリデーション
if limit > repository.MaxPageSize {
    return fmt.Errorf("limit must be <= %d", repository.MaxPageSize)
}
```

### ソート順定数

```go
const (
    SortOrderAsc  = "asc"
    SortOrderDesc = "desc"
)
```

#### 使用例

```go
// クエリパラメータのバリデーション
if sortOrder != repository.SortOrderAsc && sortOrder != repository.SortOrderDesc {
    return errors.New("sortOrder must be 'asc' or 'desc'")
}

// フィルタ設定
filter.SortOrder = repository.SortOrderAsc
```

### ソート項目定数

```go
const (
    SortByCreatedAt = "createdAt"
    SortByUpdatedAt = "updatedAt"
    SortByDueDate   = "dueDate"
    SortByPriority  = "priority"
)
```

#### 使用例

```go
// 有効なソート項目のチェック
validSortFields := []string{
    repository.SortByCreatedAt,
    repository.SortByUpdatedAt,
    repository.SortByDueDate,
    repository.SortByPriority,
}

// クエリパラメータのバリデーション
func isValidSortBy(sortBy string) bool {
    switch sortBy {
    case repository.SortByCreatedAt,
         repository.SortByUpdatedAt,
         repository.SortByDueDate,
         repository.SortByPriority:
        return true
    }
    return false
}
```

## プレゼンテーション層での使用例

### REST API (Echo + go-playground/validator)

```go
package rest

import (
    "github.com/isurugikeito/todo-app-backend/internal/domain/entity"
    "github.com/isurugikeito/todo-app-backend/internal/domain/repository"
)

// CreateTodoRequest はTODO作成リクエスト
type CreateTodoRequest struct {
    Title       string `json:"title" validate:"required,min=1,max=100"`           // entity.TodoTitleMinLength, TodoTitleMaxLength
    Description string `json:"description" validate:"omitempty,max=1000"`        // entity.TodoDescriptionMaxLength
    Status      string `json:"status" validate:"omitempty,oneof=TODO IN_PROGRESS DONE"` // entity.TodoStatus
    Priority    string `json:"priority" validate:"omitempty,oneof=LOW MEDIUM HIGH"`     // entity.TodoPriority
}

// ListTodosQuery はTODO一覧取得クエリパラメータ
type ListTodosQuery struct {
    Status    string `query:"status" validate:"omitempty,oneof=TODO IN_PROGRESS DONE"`
    Priority  string `query:"priority" validate:"omitempty,oneof=LOW MEDIUM HIGH"`
    SortBy    string `query:"sortBy" validate:"omitempty,oneof=createdAt updatedAt dueDate priority"` // repository.SortBy*
    SortOrder string `query:"sortOrder" validate:"omitempty,oneof=asc desc"`                          // repository.SortOrder*
    Limit     int    `query:"limit" validate:"omitempty,min=1,max=100"`                               // repository.MaxPageSize
    Offset    int    `query:"offset" validate:"omitempty,min=0"`
}

// バリデーションヘルパー関数
func validateTodoTitle(title string) error {
    if len(title) < entity.TodoTitleMinLength {
        return entity.ErrTitleRequired
    }
    if len(title) > entity.TodoTitleMaxLength {
        return entity.ErrTitleTooLong
    }
    return nil
}
```

### GraphQL (gqlgen)

```graphql
# schema.graphql

input CreateTodoInput {
  title: String!         # 1-100文字（entity.TodoTitleMaxLength）
  description: String    # 最大1000文字（entity.TodoDescriptionMaxLength）
  status: TodoStatus     # TODO | IN_PROGRESS | DONE
  priority: TodoPriority # LOW | MEDIUM | HIGH
  dueDate: Time
}

input TodoFilterInput {
  status: TodoStatus
  priority: TodoPriority
  sortBy: TodoSortField = CREATED_AT      # デフォルト（repository.DefaultSortBy）
  sortOrder: SortOrder = DESC             # デフォルト（repository.DefaultSortOrder）
  limit: Int = 20                         # デフォルト（repository.DefaultPageSize）
  offset: Int = 0
}

enum TodoStatus {
  TODO
  IN_PROGRESS
  DONE
}

enum TodoPriority {
  LOW
  MEDIUM
  HIGH
}

enum TodoSortField {
  CREATED_AT  # repository.SortByCreatedAt
  UPDATED_AT  # repository.SortByUpdatedAt
  DUE_DATE    # repository.SortByDueDate
  PRIORITY    # repository.SortByPriority
}

enum SortOrder {
  ASC   # repository.SortOrderAsc
  DESC  # repository.SortOrderDesc
}
```

```go
// resolver.go
func (r *mutationResolver) CreateTodo(ctx context.Context, input CreateTodoInput) (*Todo, error) {
    // バリデーション
    if len(input.Title) < entity.TodoTitleMinLength {
        return nil, entity.ErrTitleRequired
    }
    if len(input.Title) > entity.TodoTitleMaxLength {
        return nil, entity.ErrTitleTooLong
    }

    // 以降の処理...
}
```

### gRPC (Protocol Buffers)

```protobuf
// todo.proto

message CreateTodoRequest {
  string title = 1;        // 1-100文字（entity.TodoTitleMaxLength）
  string description = 2;  // 最大1000文字（entity.TodoDescriptionMaxLength）
  TodoStatus status = 3;   // TODO | IN_PROGRESS | DONE
  TodoPriority priority = 4; // LOW | MEDIUM | HIGH
  google.protobuf.Timestamp due_date = 5;
}

message ListTodosRequest {
  TodoStatus status = 1;
  TodoPriority priority = 2;
  string sort_by = 3;      // "createdAt" | "updatedAt" | "dueDate" | "priority"
  string sort_order = 4;   // "asc" | "desc"
  int32 limit = 5;         // 最大100（repository.MaxPageSize）
  int32 offset = 6;
}

enum TodoStatus {
  TODO = 0;
  IN_PROGRESS = 1;
  DONE = 2;
}

enum TodoPriority {
  LOW = 0;
  MEDIUM = 1;
  HIGH = 2;
}
```

```go
// grpc_service.go
func (s *todoService) CreateTodo(ctx context.Context, req *pb.CreateTodoRequest) (*pb.TodoResponse, error) {
    // バリデーション
    if len(req.Title) < entity.TodoTitleMinLength {
        return nil, status.Error(codes.InvalidArgument, entity.ErrTitleRequired.Error())
    }
    if len(req.Title) > entity.TodoTitleMaxLength {
        return nil, status.Error(codes.InvalidArgument, entity.ErrTitleTooLong.Error())
    }

    // 以降の処理...
}
```

## まとめ

### エンティティ定数

| 定数名 | 値 | 用途 |
|-------|---|------|
| `TodoTitleMinLength` | 1 | タイトル最小文字数 |
| `TodoTitleMaxLength` | 100 | タイトル最大文字数 |
| `TodoDescriptionMaxLength` | 1000 | 説明最大文字数 |

### ステータス定数

| 定数名 | 値 | 説明 |
|-------|---|------|
| `TodoStatusTodo` | "TODO" | 未着手 |
| `TodoStatusInProgress` | "IN_PROGRESS" | 進行中 |
| `TodoStatusDone` | "DONE" | 完了 |

### 優先度定数

| 定数名 | 値 | 数値 | 説明 |
|-------|---|------|------|
| `TodoPriorityLow` | "LOW" | 1 | 低優先度 |
| `TodoPriorityMedium` | "MEDIUM" | 2 | 中優先度 |
| `TodoPriorityHigh` | "HIGH" | 3 | 高優先度 |

### ページネーション定数

| 定数名 | 値 | 用途 |
|-------|---|------|
| `DefaultPageSize` | 20 | デフォルトページサイズ |
| `MaxPageSize` | 100 | 最大ページサイズ |
| `DefaultSortBy` | "createdAt" | デフォルトソート項目 |
| `DefaultSortOrder` | "desc" | デフォルトソート順 |

### ソート定数

| 定数名 | 値 | 用途 |
|-------|---|------|
| `SortOrderAsc` | "asc" | 昇順 |
| `SortOrderDesc` | "desc" | 降順 |
| `SortByCreatedAt` | "createdAt" | 作成日時ソート |
| `SortByUpdatedAt` | "updatedAt" | 更新日時ソート |
| `SortByDueDate` | "dueDate" | 期限日時ソート |
| `SortByPriority` | "priority" | 優先度ソート |

## 利点

✅ **一貫性**: すべての層で同じ値を使用
✅ **保守性**: 値の変更が一箇所で済む
✅ **可読性**: マジックナンバーの排除
✅ **型安全性**: 定数による型チェック
✅ **ドキュメント**: 定数名が仕様のドキュメントになる
