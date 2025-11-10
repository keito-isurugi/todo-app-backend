# インフラストラクチャ層の実装

## 概要

このドキュメントは、TODO管理アプリケーションのインフラストラクチャ層の実装について説明します。インフラストラクチャ層は、データベースアクセス、外部サービスとの連携など、技術的な実装の詳細を担当します。

## ディレクトリ構成

```
internal/infrastructure/
├── database/
│   ├── connection.go           # データベース接続管理
│   ├── transaction.go          # トランザクション管理
│   ├── model/
│   │   └── todo.go            # GORMモデル定義
│   └── mapper/
│       ├── todo_mapper.go      # ドメイン⇔モデル変換
│       └── todo_mapper_test.go # マッパーテスト
└── persistence/
    ├── todo_repository_impl.go      # リポジトリ実装
    └── todo_repository_impl_test.go # 統合テスト
```

## コンポーネント詳細

### 1. データベース接続管理

#### connection.go

データベース接続の確立とコネクションプールの管理を行います。

**主な機能：**

- PostgreSQL接続の確立
- コネクションプール設定（MaxIdleConns, MaxOpenConns, ConnMaxLifetime）
- 接続確認（Ping）
- ログレベル設定
- UTC時刻での動作保証

**Config構造体：**

```go
type Config struct {
    Host            string
    Port            string
    User            string
    Password        string
    Database        string
    SSLMode         string
    MaxIdleConns    int           // アイドル接続数の最大値
    MaxOpenConns    int           // オープン接続数の最大値
    ConnMaxLifetime time.Duration // 接続の最大生存時間
    LogLevel        logger.LogLevel
}
```

**使用例：**

```go
cfg := &database.Config{
    Host:            "localhost",
    Port:            "5432",
    User:            "postgres",
    Password:        "postgres",
    Database:        "todo_app",
    SSLMode:         "disable",
    MaxIdleConns:    10,
    MaxOpenConns:    100,
    ConnMaxLifetime: time.Hour,
    LogLevel:        logger.Info,
}

db, err := database.NewConnection(cfg)
if err != nil {
    log.Fatal(err)
}
defer database.Close(db)
```

### 2. トランザクション管理

#### transaction.go

トランザクションの開始、コミット、ロールバックを自動的に管理します。

**主な機能：**

- トランザクションの自動管理
- エラー時の自動ロールバック
- パニック時の自動ロールバック
- 成功時の自動コミット

**使用例：**

```go
tm := database.NewTransactionManager(db)

err := tm.Transaction(ctx, func(tx *gorm.DB) error {
    // トランザクション内での処理
    repo := persistence.NewTodoRepository(tx)

    if err := repo.Create(ctx, todo1); err != nil {
        return err // 自動的にロールバック
    }

    if err := repo.Create(ctx, todo2); err != nil {
        return err // 自動的にロールバック
    }

    return nil // 自動的にコミット
})
```

### 3. GORMモデル

#### model/todo.go

データベーステーブルと対応するGORMモデルを定義します。

**特徴：**

- UUID型のプライマリキー
- GORM構造体タグによるカラム定義
- テーブル名のカスタマイズ（`TableName()`メソッド）
- 論理削除対応（`gorm.DeletedAt`）

**モデル定義：**

```go
type Todo struct {
    ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
    Title       string         `gorm:"type:varchar(100);not null"`
    Description *string        `gorm:"type:text"`
    Status      string         `gorm:"type:varchar(20);not null;default:'TODO'"`
    Priority    string         `gorm:"type:varchar(10);not null;default:'MEDIUM'"`
    DueDate     *time.Time     `gorm:"type:timestamptz"`
    CreatedAt   time.Time      `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP"`
    UpdatedAt   time.Time      `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP"`
    DeletedAt   gorm.DeletedAt `gorm:"type:timestamptz;index"`
}
```

### 4. マッパー

#### mapper/todo_mapper.go

ドメインエンティティとGORMモデル間の変換を行います。

**主な関数：**

1. **ToModel** - ドメインエンティティをGORMモデルに変換
2. **ToEntity** - GORMモデルをドメインエンティティに変換
3. **ToEntities** - 複数のGORMモデルをドメインエンティティのスライスに変換

**使用例：**

```go
// ドメイン → モデル
domainTodo := &entity.Todo{...}
gormModel := mapper.ToModel(domainTodo)

// モデル → ドメイン
gormModel := &model.Todo{...}
domainTodo := mapper.ToEntity(gormModel)

// 複数変換
gormModels := []*model.Todo{...}
domainTodos := mapper.ToEntities(gormModels)
```

### 5. リポジトリ実装

#### persistence/todo_repository_impl.go

`repository.TodoRepository`インターフェースの実装を提供します。

**実装メソッド：**

| メソッド | 説明 | 特記事項 |
|---------|------|---------|
| `Create` | TODOを新規作成 | 作成後、IDとタイムスタンプが自動設定される |
| `FindByID` | IDでTODOを検索 | 見つからない場合は`ErrTodoNotFound` |
| `FindAll` | 条件に一致するTODOを取得 | フィルター、ソート、ページネーション対応 |
| `Update` | TODOを更新 | 更新後のデータを再取得して返す |
| `Delete` | TODOを論理削除 | `deleted_at`にタイムスタンプを設定 |
| `HardDelete` | TODOを物理削除 | データベースから完全に削除 |
| `CountByStatus` | ステータス別の件数を取得 | 統計情報取得用 |
| `CountByPriority` | 優先度別の件数を取得 | 統計情報取得用 |
| `FindOverdue` | 期限切れのTODOを取得 | 完了済みは除外 |

**フィルター適用：**

```go
filter := &repository.TodoFilter{
    Status:    ptrToStatus(entity.TodoStatusTodo),
    Priority:  ptrToPriority(entity.TodoPriorityHigh),
    SortBy:    repository.SortByDueDate,
    SortOrder: repository.SortOrderAsc,
    Limit:     20,
    Offset:    0,
}

todos, total, err := repo.FindAll(ctx, filter)
```

**ソート対応フィールド：**

- `createdAt` - 作成日時
- `updatedAt` - 更新日時
- `dueDate` - 期限
- `priority` - 優先度

## テスト

### ユニットテスト

#### mapper_test.go

マッパーの変換ロジックをテストします。

**テストケース：**

- `TestToModel` - ドメインエンティティからGORMモデルへの変換
- `TestToEntity` - GORMモデルからドメインエンティティへの変換
- `TestToEntities` - 複数変換
- `TestToEntities_EmptySlice` - 空スライスの処理

**実行方法：**

```bash
go test ./internal/infrastructure/database/mapper/... -v
```

### 統合テスト

#### todo_repository_impl_test.go

実際のPostgreSQLデータベースを使用した統合テストを行います。

**前提条件：**

- PostgreSQLが起動していること（Docker Compose推奨）
- データベース接続情報が正しいこと
  - Host: localhost
  - Port: 5432
  - User: postgres
  - Password: postgres
  - Database: todo_app

**テストケース：**

| テスト名 | 説明 |
|---------|------|
| `TestTodoRepositoryImpl_Create` | TODOの作成 |
| `TestTodoRepositoryImpl_FindByID` | IDによる検索 |
| `TestTodoRepositoryImpl_FindAll` | フィルター、ソート、ページネーション |
| `TestTodoRepositoryImpl_Update` | TODOの更新 |
| `TestTodoRepositoryImpl_Delete` | 論理削除 |
| `TestTodoRepositoryImpl_HardDelete` | 物理削除 |
| `TestTodoRepositoryImpl_CountByStatus` | ステータス別集計 |
| `TestTodoRepositoryImpl_CountByPriority` | 優先度別集計 |
| `TestTodoRepositoryImpl_FindOverdue` | 期限切れTODO検索 |

**実行方法：**

```bash
# Docker環境を起動
docker compose up -d

# マイグレーション実行
make migrate-up

# テスト実行
go test ./internal/infrastructure/persistence/... -v
```

**テスト実行結果：**

```
=== RUN   TestTodoRepositoryImpl_Create
--- PASS: TestTodoRepositoryImpl_Create (0.03s)
=== RUN   TestTodoRepositoryImpl_FindByID
--- PASS: TestTodoRepositoryImpl_FindByID (0.02s)
=== RUN   TestTodoRepositoryImpl_FindAll
=== RUN   TestTodoRepositoryImpl_FindAll/no_filter
=== RUN   TestTodoRepositoryImpl_FindAll/filter_by_status
=== RUN   TestTodoRepositoryImpl_FindAll/filter_by_priority
=== RUN   TestTodoRepositoryImpl_FindAll/with_pagination
--- PASS: TestTodoRepositoryImpl_FindAll (0.03s)
    --- PASS: TestTodoRepositoryImpl_FindAll/no_filter (0.00s)
    --- PASS: TestTodoRepositoryImpl_FindAll/filter_by_status (0.00s)
    --- PASS: TestTodoRepositoryImpl_FindAll/filter_by_priority (0.00s)
    --- PASS: TestTodoRepositoryImpl_FindAll/with_pagination (0.00s)
=== RUN   TestTodoRepositoryImpl_Update
--- PASS: TestTodoRepositoryImpl_Update (0.02s)
=== RUN   TestTodoRepositoryImpl_Delete
--- PASS: TestTodoRepositoryImpl_Delete (0.02s)
=== RUN   TestTodoRepositoryImpl_HardDelete
--- PASS: TestTodoRepositoryImpl_HardDelete (0.01s)
=== RUN   TestTodoRepositoryImpl_CountByStatus
--- PASS: TestTodoRepositoryImpl_CountByStatus (0.01s)
=== RUN   TestTodoRepositoryImpl_CountByPriority
--- PASS: TestTodoRepositoryImpl_CountByPriority (0.01s)
=== RUN   TestTodoRepositoryImpl_FindOverdue
--- PASS: TestTodoRepositoryImpl_FindOverdue (0.01s)
PASS
ok  	github.com/isurugikeito/todo-app-backend/internal/infrastructure/persistence	0.410s
```

## エラーハンドリング

### データベースエラーの変換

リポジトリ実装では、GORMのエラーをドメイン層のエラーに変換します。

**変換例：**

```go
if err := r.db.First(&m, "id = ?", id).Error; err != nil {
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, entity.ErrTodoNotFound  // ドメインエラーに変換
    }
    return nil, fmt.Errorf("failed to find todo: %w", err)
}
```

### トランザクションエラー

トランザクション管理では、以下のエラーを適切に処理します：

- トランザクション開始エラー
- ロールバックエラー（元のエラーと合わせて返す）
- コミットエラー
- パニック（自動的にロールバックして再パニック）

## パフォーマンス最適化

### コネクションプール設定

推奨設定値（.envファイル）：

```env
DB_MAX_IDLE_CONNS=10      # アイドル接続数
DB_MAX_OPEN_CONNS=100     # 最大接続数
DB_CONN_MAX_LIFETIME=3600 # 接続の最大生存時間（秒）
```

### インデックス活用

以下のインデックスがマイグレーションで作成されます：

- `idx_todos_status` - ステータス検索
- `idx_todos_priority` - 優先度検索
- `idx_todos_due_date` - 期限検索
- `idx_todos_created_at` - 作成日時ソート
- `idx_todos_updated_at` - 更新日時ソート
- `idx_todos_deleted_at` - 論理削除フィルタ
- `idx_todos_status_priority` - 複合条件検索

### クエリ最適化

- `FindAll`では、カウントクエリとデータ取得クエリを分離
- ページネーションにより、大量データ取得を回避
- 必要な列のみを取得（SELECT *は避ける - 将来的に最適化可能）

## 使用例

### 基本的な使用フロー

```go
// 1. データベース接続
cfg := &database.Config{
    Host:            os.Getenv("DB_HOST"),
    Port:            os.Getenv("DB_PORT"),
    User:            os.Getenv("DB_USER"),
    Password:        os.Getenv("DB_PASSWORD"),
    Database:        os.Getenv("DB_NAME"),
    SSLMode:         os.Getenv("DB_SSLMODE"),
    MaxIdleConns:    10,
    MaxOpenConns:    100,
    ConnMaxLifetime: time.Hour,
    LogLevel:        logger.Info,
}

db, err := database.NewConnection(cfg)
if err != nil {
    log.Fatal(err)
}
defer database.Close(db)

// 2. リポジトリ作成
repo := persistence.NewTodoRepository(db)

// 3. CRUD操作
ctx := context.Background()

// 作成
todo := &entity.Todo{
    Title:    "新しいタスク",
    Status:   entity.TodoStatusTodo,
    Priority: entity.TodoPriorityHigh,
}
if err := repo.Create(ctx, todo); err != nil {
    log.Fatal(err)
}

// 検索
found, err := repo.FindByID(ctx, todo.ID)
if err != nil {
    log.Fatal(err)
}

// 更新
found.Status = entity.TodoStatusInProgress
if err := repo.Update(ctx, found); err != nil {
    log.Fatal(err)
}

// 削除
if err := repo.Delete(ctx, found.ID); err != nil {
    log.Fatal(err)
}
```

### トランザクションを使用した例

```go
tm := database.NewTransactionManager(db)

err := tm.Transaction(ctx, func(tx *gorm.DB) error {
    repo := persistence.NewTodoRepository(tx)

    // 複数の操作をトランザクション内で実行
    for _, title := range []string{"Task 1", "Task 2", "Task 3"} {
        todo := &entity.Todo{
            Title:    title,
            Status:   entity.TodoStatusTodo,
            Priority: entity.TodoPriorityMedium,
        }
        if err := repo.Create(ctx, todo); err != nil {
            return err // エラー時は自動ロールバック
        }
    }

    return nil // 成功時は自動コミット
})

if err != nil {
    log.Printf("Transaction failed: %v", err)
}
```

## まとめ

インフラストラクチャ層の実装により、以下が実現されました：

✅ PostgreSQLへの接続とコネクションプール管理
✅ トランザクション管理の自動化
✅ ドメイン層とデータベース層の完全な分離
✅ GORM を使用した型安全なデータベースアクセス
✅ 論理削除と物理削除の両方をサポート
✅ フィルター、ソート、ページネーション機能
✅ 包括的な統合テスト（全テストパス）

次のステップとして、以下の実装が可能です：

1. **ユースケース層の実装** - ビジネスロジックのオーケストレーション
2. **共通パッケージの実装** - エラーハンドリング、ロギング、バリデーション
3. **REST API層の実装** - Echoハンドラーとルーティング
