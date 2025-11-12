# GraphQL API実装

## 概要

このドキュメントは、TODO管理アプリケーションのGraphQL API実装について説明します。GraphQL APIは、REST APIと同じビジネスロジック層（usecase）を使用して実装されており、クライアントが必要なフィールドのみを取得できる柔軟なクエリ機能を提供します。

## 実装完了したファイル

```
api/graphql/
└── schema.graphql                              # GraphQLスキーマ定義

cmd/graphql/
└── main.go                                      # GraphQLサーバーエントリーポイント

internal/interface/graphql/
├── generated.go                                # gqlgen生成コード
├── models_gen.go                               # モデル定義（自動生成）
├── resolver.go                                 # Resolver構造体
├── schema.resolvers.go                         # リゾルバー実装
├── converters.go                               # 型変換ヘルパー
└── scalars.go                                  # カスタムスカラー型実装

gqlgen.yml                                      # gqlgen設定ファイル
```

## GraphQLエンドポイント

### エンドポイント

```
POST /graphql
```

### GraphQL Playground（開発環境のみ）

```
GET /playground
```

開発環境では、ブラウザからGraphQL Playgroundにアクセスして、インタラクティブにクエリを実行できます。

### ヘルスチェック

```
GET /health
```

**レスポンス例:**
```json
{
  "status": "ok",
  "service": "todo-app-backend-graphql",
  "version": "1.0.0"
}
```

## GraphQLスキーマ

### 型定義

#### Todo型

```graphql
type Todo {
  id: String!
  title: String!
  description: String
  status: TodoStatus!
  priority: TodoPriority!
  dueDate: Time
  createdAt: Time!
  updatedAt: Time!
}
```

#### TodoStatus列挙型

```graphql
enum TodoStatus {
  TODO
  IN_PROGRESS
  DONE
}
```

#### TodoPriority列挙型

```graphql
enum TodoPriority {
  LOW
  MEDIUM
  HIGH
}
```

#### TodoConnection型（ページネーション対応）

```graphql
type TodoConnection {
  items: [Todo!]!
  total: Int!
  page: Int!
  pageSize: Int!
  totalPages: Int!
}
```

#### TodoStats型

```graphql
type TodoStats {
  totalCount: Int!
  countByStatus: StatusCount!
  countByPriority: PriorityCount!
  overdueCount: Int!
}

type StatusCount {
  todo: Int!
  inProgress: Int!
  done: Int!
}

type PriorityCount {
  low: Int!
  medium: Int!
  high: Int!
}
```

## Query操作

### 1. 単一TODO取得

```graphql
query GetTodo {
  todo(id: "550e8400-e29b-41d4-a716-446655440000") {
    id
    title
    description
    status
    priority
    dueDate
    createdAt
    updatedAt
  }
}
```

**レスポンス例:**
```json
{
  "data": {
    "todo": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "新しいタスク",
      "description": "説明",
      "status": "TODO",
      "priority": "HIGH",
      "dueDate": "2025-11-01T00:00:00Z",
      "createdAt": "2025-10-30T12:00:00Z",
      "updatedAt": "2025-10-30T12:00:00Z"
    }
  }
}
```

### 2. TODO一覧取得（フィルタリング・ソート・ページネーション対応）

```graphql
query ListTodos {
  todos(
    filter: {
      status: TODO
      priority: HIGH
      sortBy: CREATED_AT
      sortOrder: DESC
      limit: 20
      offset: 0
    }
  ) {
    items {
      id
      title
      status
      priority
    }
    total
    page
    pageSize
    totalPages
  }
}
```

**フィルタオプション:**
- `status`: `TODO`, `IN_PROGRESS`, `DONE`（オプション）
- `priority`: `LOW`, `MEDIUM`, `HIGH`（オプション）
- `sortBy`: `CREATED_AT`, `UPDATED_AT`, `DUE_DATE`, `PRIORITY`（オプション、デフォルト: `CREATED_AT`）
- `sortOrder`: `ASC`, `DESC`（オプション、デフォルト: `DESC`）
- `limit`: 取得件数（オプション、デフォルト: 20、最大: 100）
- `offset`: スキップ件数（オプション、デフォルト: 0）

**レスポンス例:**
```json
{
  "data": {
    "todos": {
      "items": [
        {
          "id": "550e8400-e29b-41d4-a716-446655440000",
          "title": "タスク1",
          "status": "TODO",
          "priority": "HIGH"
        }
      ],
      "total": 50,
      "page": 1,
      "pageSize": 20,
      "totalPages": 3
    }
  }
}
```

### 3. TODO統計情報取得

```graphql
query GetTodoStats {
  todoStats {
    totalCount
    countByStatus {
      todo
      inProgress
      done
    }
    countByPriority {
      low
      medium
      high
    }
    overdueCount
  }
}
```

**レスポンス例:**
```json
{
  "data": {
    "todoStats": {
      "totalCount": 50,
      "countByStatus": {
        "todo": 20,
        "inProgress": 15,
        "done": 15
      },
      "countByPriority": {
        "low": 10,
        "medium": 25,
        "high": 15
      },
      "overdueCount": 5
    }
  }
}
```

### 4. 期限切れTODO取得

```graphql
query GetOverdueTodos {
  overdueTodos(limit: 20) {
    id
    title
    status
    priority
    dueDate
  }
}
```

**レスポンス例:**
```json
{
  "data": {
    "overdueTodos": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "title": "期限切れタスク",
        "status": "TODO",
        "priority": "HIGH",
        "dueDate": "2025-10-01T00:00:00Z"
      }
    ]
  }
}
```

## Mutation操作

### 1. TODO作成

```graphql
mutation CreateTodo {
  createTodo(
    input: {
      title: "新しいタスク"
      description: "説明（オプション）"
      status: TODO
      priority: HIGH
      dueDate: "2025-11-01T00:00:00Z"
    }
  ) {
    id
    title
    description
    status
    priority
    dueDate
    createdAt
    updatedAt
  }
}
```

**入力フィールド:**
- `title`: 必須、1-100文字
- `description`: オプション、最大1000文字
- `status`: オプション、デフォルト: `TODO`
- `priority`: オプション、デフォルト: `MEDIUM`
- `dueDate`: オプション、ISO 8601形式

**レスポンス例:**
```json
{
  "data": {
    "createTodo": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "新しいタスク",
      "description": "説明（オプション）",
      "status": "TODO",
      "priority": "HIGH",
      "dueDate": "2025-11-01T00:00:00Z",
      "createdAt": "2025-10-30T12:00:00Z",
      "updatedAt": "2025-10-30T12:00:00Z"
    }
  }
}
```

### 2. TODO更新

```graphql
mutation UpdateTodo {
  updateTodo(
    id: "550e8400-e29b-41d4-a716-446655440000"
    input: {
      title: "更新されたタイトル"
      status: IN_PROGRESS
    }
  ) {
    id
    title
    status
    updatedAt
  }
}
```

**入力フィールド（すべてオプション）:**
- `title`: 1-100文字
- `description`: 最大1000文字
- `status`: `TODO`, `IN_PROGRESS`, `DONE`
- `priority`: `LOW`, `MEDIUM`, `HIGH`
- `dueDate`: ISO 8601形式

**レスポンス例:**
```json
{
  "data": {
    "updateTodo": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "更新されたタイトル",
      "status": "IN_PROGRESS",
      "updatedAt": "2025-10-30T13:00:00Z"
    }
  }
}
```

### 3. TODO削除

```graphql
mutation DeleteTodo {
  deleteTodo(id: "550e8400-e29b-41d4-a716-446655440000") {
    success
    message
  }
}
```

**レスポンス例:**
```json
{
  "data": {
    "deleteTodo": {
      "success": true,
      "message": "TODO deleted successfully"
    }
  }
}
```

## エラーハンドリング

GraphQL APIは、REST APIと同じエラーハンドリング機構を使用しています。エラーはGraphQLの標準的なエラーレスポンス形式で返されます。

**エラーレスポンス例:**
```json
{
  "errors": [
    {
      "message": "TODO not found",
      "extensions": {
        "code": "NOT_FOUND"
      },
      "path": ["todo"]
    }
  ],
  "data": null
}
```

**エラーコード:**
- `BAD_REQUEST` (400) - 不正なリクエスト
- `VALIDATION_ERROR` (422) - バリデーションエラー
- `NOT_FOUND` (404) - リソースが見つからない
- `INTERNAL_SERVER_ERROR` (500) - サーバー内部エラー

**バリデーションエラー例:**
```json
{
  "errors": [
    {
      "message": "Validation failed",
      "extensions": {
        "code": "VALIDATION_ERROR",
        "details": {
          "errors": [
            {
              "field": "title",
              "message": "タイトルは1文字以上100文字以内で入力してください"
            }
          ]
        }
      },
      "path": ["createTodo"]
    }
  ],
  "data": null
}
```

## GraphQLの特徴

### 1. 必要なフィールドのみ取得

GraphQLでは、クライアントが必要なフィールドのみを指定して取得できます。

**例: タイトルとステータスのみ取得**
```graphql
query GetTodo {
  todo(id: "550e8400-e29b-41d4-a716-446655440000") {
    title
    status
  }
}
```

### 2. 複数リソースを1回のリクエストで取得

1つのクエリで複数のリソースを取得できます。

```graphql
query GetTodosAndStats {
  todos(filter: { status: TODO }) {
    items {
      id
      title
    }
    total
  }
  todoStats {
    totalCount
    overdueCount
  }
}
```

### 3. 型安全性

GraphQLスキーマにより、クエリの型安全性が保証されます。

## 主な機能

### 1. リゾルバー層
- ✅ 全Query操作の実装（4つ）
- ✅ 全Mutation操作の実装（3つ）
- ✅ 型変換ヘルパー関数
- ✅ エラーハンドリング
- ✅ ロギング

### 2. スキーマ定義
- ✅ GraphQL Schema Definition Language
- ✅ カスタムスカラー型（Time）
- ✅ 列挙型定義
- ✅ 入力型定義

### 3. コード生成
- ✅ gqlgenによる自動コード生成
- ✅ 型安全なリゾルバー実装
- ✅ モデル定義の自動生成

### 4. サーバー
- ✅ Echoフレームワーク統合
- ✅ GraphQL Playground（開発環境）
- ✅ グレースフルシャットダウン
- ✅ CORS設定
- ✅ セキュリティヘッダー

### 5. 統合
- ✅ REST APIと同じusecase層を使用
- ✅ 一貫性のあるエラーハンドリング
- ✅ 共通のビジネスロジック

## 使用例

### cURLでの実行例

```bash
# TODO作成
curl -X POST http://localhost:8081/graphql \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation { createTodo(input: { title: \"新しいタスク\", priority: HIGH }) { id title status } }"
  }'

# TODO一覧取得
curl -X POST http://localhost:8081/graphql \
  -H "Content-Type: application/json" \
  -d '{
    "query": "query { todos(filter: { limit: 10 }) { items { id title status } total } }"
  }'

# 統計情報取得
curl -X POST http://localhost:8081/graphql \
  -H "Content-Type: application/json" \
  -d '{
    "query": "query { todoStats { totalCount overdueCount } }"
  }'
```

### GraphQL Playgroundでの実行

1. ブラウザで `http://localhost:8081/playground` にアクセス
2. 左側のエディタにクエリを入力
3. 「Play」ボタンをクリックして実行
4. 右側に結果が表示されます

## 起動方法

### 開発環境

```bash
# ビルド
make build-graphql

# 実行
make run-graphql

# または直接実行
go run cmd/graphql/main.go
```

### 環境変数

GraphQLサーバーは以下の環境変数を使用します：

- `GRAPHQL_PORT`: GraphQLサーバーのポート番号（デフォルト: 8081）
- `DB_HOST`: データベースホスト（デフォルト: localhost）
- `DB_PORT`: データベースポート（デフォルト: 5432）
- `DB_USER`: データベースユーザー（デフォルト: postgres）
- `DB_PASSWORD`: データベースパスワード（デフォルト: postgres）
- `DB_NAME`: データベース名（デフォルト: todo_app）
- `LOG_LEVEL`: ログレベル（デフォルト: info）
- `CORS_ALLOWED_ORIGINS`: CORS許可オリジン（カンマ区切り）

## コード生成

スキーマを変更した場合は、以下のコマンドでコードを再生成します：

```bash
make graphql-gen
```

または：

```bash
gqlgen generate
```

## REST APIとの比較

| 項目 | REST API | GraphQL API |
|------|----------|-------------|
| エンドポイント | 複数（/api/todos, /api/todos/:id など） | 単一（/graphql） |
| データ取得 | 固定（全フィールド） | 柔軟（必要なフィールドのみ） |
| 複数リソース取得 | 複数リクエスト必要 | 1回のリクエストで可能 |
| 型安全性 | ランタイム | コンパイル時 |
| キャッシング | HTTPキャッシュ | クエリベース |
| 学習曲線 | 低 | 中 |

## 次のステップ

GraphQL API実装が完了しました。今後の実装候補：

1. **サブスクリプション** - リアルタイム更新機能
2. **データローダー** - N+1問題の解決
3. **クエリ複雑度制限** - パフォーマンス保護
4. **認証・認可** - JWT統合
5. **フィールドレベルの権限管理** - セキュリティ強化

