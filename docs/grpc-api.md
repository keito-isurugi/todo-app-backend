# gRPC API実装

## 概要

このドキュメントは、TODO管理アプリケーションのgRPC API実装について説明します。gRPC APIは、REST APIやGraphQL APIと同じビジネスロジック層（usecase）を使用して実装されており、型安全で高速なバイナリプロトコルによる通信を提供します。

## 実装完了したファイル

```
api/proto/
├── todo.proto                    # Protocol Buffers定義
├── todo.pb.go                    # メッセージ型定義（自動生成）
└── todo_grpc.pb.go               # gRPCサービスインターフェース（自動生成）

cmd/grpc/
└── main.go                        # gRPCサーバーエントリーポイント

internal/interface/grpc/
├── todo_service.go                # gRPCサービス実装
├── converters.go                  # 型変換ヘルパー
└── errors.go                     # エラーハンドリング
```

## gRPCエンドポイント

### エンドポイント

```
localhost:50051
```

デフォルトポートは `50051` です。環境変数 `GRPC_PORT` で変更可能です。

## Protocol Buffers定義

### サービス定義

```protobuf
service TodoService {
  rpc CreateTodo(CreateTodoRequest) returns (TodoResponse);
  rpc GetTodo(GetTodoRequest) returns (TodoResponse);
  rpc ListTodos(ListTodosRequest) returns (ListTodosResponse);
  rpc UpdateTodo(UpdateTodoRequest) returns (TodoResponse);
  rpc DeleteTodo(DeleteTodoRequest) returns (DeleteResponse);
  rpc GetStats(GetStatsRequest) returns (StatsResponse);
  rpc GetOverdueTodos(GetOverdueTodosRequest) returns (ListTodosResponse);
}
```

### メッセージ型定義

#### CreateTodoRequest

```protobuf
message CreateTodoRequest {
  string title = 1;                              // 必須、1-100文字
  string description = 2;                        // オプション、最大1000文字
  TodoStatus status = 3;                         // オプション、デフォルト: TODO
  TodoPriority priority = 4;                     // オプション、デフォルト: MEDIUM
  google.protobuf.Timestamp due_date = 5;        // オプション
}
```

#### GetTodoRequest

```protobuf
message GetTodoRequest {
  string id = 1;                                 // UUID形式
}
```

#### ListTodosRequest

```protobuf
message ListTodosRequest {
  TodoStatus status = 1;                         // オプション
  TodoPriority priority = 2;                     // オプション
  string sort_by = 3;                            // オプション: "createdAt", "updatedAt", "dueDate", "priority"
  string sort_order = 4;                         // オプション: "asc", "desc"
  int32 limit = 5;                               // オプション、デフォルト: 20、最大: 100
  int32 offset = 6;                              // オプション、デフォルト: 0
}
```

#### UpdateTodoRequest

```protobuf
message UpdateTodoRequest {
  string id = 1;                                 // UUID形式
  string title = 2;                              // オプション、1-100文字
  string description = 3;                        // オプション、最大1000文字
  TodoStatus status = 4;                        // オプション
  TodoPriority priority = 5;                    // オプション
  google.protobuf.Timestamp due_date = 6;        // オプション
}
```

#### DeleteTodoRequest

```protobuf
message DeleteTodoRequest {
  string id = 1;                                 // UUID形式
}
```

#### GetStatsRequest

```protobuf
message GetStatsRequest {
  // 空メッセージ
}
```

#### GetOverdueTodosRequest

```protobuf
message GetOverdueTodosRequest {
  int32 limit = 1;                               // オプション、デフォルト: 20、最大: 100
}
```

### レスポンス型定義

#### TodoResponse

```protobuf
message TodoResponse {
  string id = 1;
  string title = 2;
  string description = 3;
  TodoStatus status = 4;
  TodoPriority priority = 5;
  google.protobuf.Timestamp due_date = 6;
  google.protobuf.Timestamp created_at = 7;
  google.protobuf.Timestamp updated_at = 8;
}
```

#### ListTodosResponse

```protobuf
message ListTodosResponse {
  repeated TodoResponse items = 1;
  int64 total = 2;
  int32 page = 3;
  int32 page_size = 4;
  int32 total_pages = 5;
}
```

#### DeleteResponse

```protobuf
message DeleteResponse {
  bool success = 1;
  string message = 2;
}
```

#### StatsResponse

```protobuf
message StatsResponse {
  int64 total_count = 1;
  StatusCount count_by_status = 2;
  PriorityCount count_by_priority = 3;
  int64 overdue_count = 4;
}

message StatusCount {
  int64 todo = 1;
  int64 in_progress = 2;
  int64 done = 3;
}

message PriorityCount {
  int64 low = 1;
  int64 medium = 2;
  int64 high = 3;
}
```

### 列挙型定義

#### TodoStatus

```protobuf
enum TodoStatus {
  TODO = 0;
  IN_PROGRESS = 1;
  DONE = 2;
}
```

#### TodoPriority

```protobuf
enum TodoPriority {
  LOW = 0;
  MEDIUM = 1;
  HIGH = 2;
}
```

## RPCメソッド

### 1. CreateTodo - TODO作成

**リクエスト例:**
```json
{
  "title": "新しいタスク",
  "description": "説明（オプション）",
  "status": "TODO",
  "priority": "HIGH",
  "due_date": {
    "seconds": 1730419200,
    "nanos": 0
  }
}
```

**レスポンス例:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "新しいタスク",
  "description": "説明（オプション）",
  "status": "TODO",
  "priority": "HIGH",
  "due_date": {
    "seconds": 1730419200,
    "nanos": 0
  },
  "created_at": {
    "seconds": 1727692800,
    "nanos": 0
  },
  "updated_at": {
    "seconds": 1727692800,
    "nanos": 0
  }
}
```

### 2. GetTodo - TODO取得

**リクエスト例:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**レスポンス例:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "新しいタスク",
  "status": "TODO",
  "priority": "HIGH",
  "created_at": {
    "seconds": 1727692800,
    "nanos": 0
  },
  "updated_at": {
    "seconds": 1727692800,
    "nanos": 0
  }
}
```

### 3. ListTodos - TODO一覧取得

**リクエスト例:**
```json
{
  "status": "TODO",
  "priority": "HIGH",
  "sort_by": "createdAt",
  "sort_order": "desc",
  "limit": 20,
  "offset": 0
}
```

**レスポンス例:**
```json
{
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
  "page_size": 20,
  "total_pages": 3
}
```

**フィルタオプション:**
- `status`: `TODO`, `IN_PROGRESS`, `DONE`（オプション）
- `priority`: `LOW`, `MEDIUM`, `HIGH`（オプション）
- `sort_by`: `"createdAt"`, `"updatedAt"`, `"dueDate"`, `"priority"`（オプション、デフォルト: `"createdAt"`）
- `sort_order`: `"asc"`, `"desc"`（オプション、デフォルト: `"desc"`）
- `limit`: 取得件数（オプション、デフォルト: 20、最大: 100）
- `offset`: スキップ件数（オプション、デフォルト: 0）

### 4. UpdateTodo - TODO更新

**リクエスト例:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "更新されたタイトル",
  "status": "IN_PROGRESS"
}
```

**レスポンス例:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "更新されたタイトル",
  "status": "IN_PROGRESS",
  "updated_at": {
    "seconds": 1727696400,
    "nanos": 0
  }
}
```

**更新可能なフィールド（すべてオプション）:**
- `title`: 1-100文字
- `description`: 最大1000文字
- `status`: `TODO`, `IN_PROGRESS`, `DONE`
- `priority`: `LOW`, `MEDIUM`, `HIGH`
- `due_date`: ISO 8601形式のタイムスタンプ

### 5. DeleteTodo - TODO削除

**リクエスト例:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**レスポンス例:**
```json
{
  "success": true,
  "message": "TODO deleted successfully"
}
```

### 6. GetStats - 統計情報取得

**リクエスト例:**
```json
{}
```

**レスポンス例:**
```json
{
  "total_count": 50,
  "count_by_status": {
    "todo": 20,
    "in_progress": 15,
    "done": 15
  },
  "count_by_priority": {
    "low": 10,
    "medium": 25,
    "high": 15
  },
  "overdue_count": 5
}
```

### 7. GetOverdueTodos - 期限切れTODO取得

**リクエスト例:**
```json
{
  "limit": 20
}
```

**レスポンス例:**
```json
{
  "items": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "期限切れタスク",
      "status": "TODO",
      "priority": "HIGH",
      "due_date": {
        "seconds": 1725091200,
        "nanos": 0
      }
    }
  ],
  "total": 5,
  "page": 1,
  "page_size": 20,
  "total_pages": 1
}
```

## エラーハンドリング

gRPC APIは、gRPCの標準的なステータスコードを使用してエラーを返します。

**エラーレスポンス例:**
```json
{
  "code": 5,
  "message": "TODO not found",
  "details": []
}
```

**gRPCステータスコード:**
- `INVALID_ARGUMENT` (3) - 不正なリクエスト（バリデーションエラー含む）
- `NOT_FOUND` (5) - リソースが見つからない
- `INTERNAL` (13) - サーバー内部エラー
- `UNAVAILABLE` (14) - サービス利用不可

**エラーコードマッピング:**

| ドメインエラーコード | gRPCステータスコード | 説明 |
|---------------------|---------------------|------|
| BAD_REQUEST | INVALID_ARGUMENT | 不正なリクエスト |
| VALIDATION_ERROR | INVALID_ARGUMENT | バリデーションエラー |
| NOT_FOUND | NOT_FOUND | リソースが見つからない |
| INTERNAL_SERVER_ERROR | INTERNAL | サーバー内部エラー |
| SERVICE_UNAVAILABLE | UNAVAILABLE | サービス利用不可 |

## gRPCの特徴

### 1. 型安全性

Protocol Buffersにより、コンパイル時に型チェックが行われます。

### 2. 高速なバイナリプロトコル

JSONよりも効率的なバイナリシリアライゼーションにより、高速な通信が可能です。

### 3. ストリーミング対応

将来的な拡張として、サーバーストリーミングや双方向ストリーミングに対応可能です。

### 4. 言語非依存

Protocol Buffersにより、様々なプログラミング言語でクライアントを実装できます。

## 主な機能

### 1. サービス層
- ✅ 全RPCメソッドの実装（7つ）
- ✅ 型変換ヘルパー関数
- ✅ エラーハンドリング
- ✅ ロギング

### 2. Protocol Buffers定義
- ✅ サービス定義
- ✅ メッセージ型定義
- ✅ 列挙型定義
- ✅ タイムスタンプ型の使用

### 3. コード生成
- ✅ protocによる自動コード生成
- ✅ 型安全なサービス実装
- ✅ メッセージ型定義の自動生成

### 4. サーバー
- ✅ gRPCサーバーの起動
- ✅ グレースフルシャットダウン
- ✅ リフレクション対応（開発環境）
- ✅ エラーハンドリング

### 5. 統合
- ✅ REST APIと同じusecase層を使用
- ✅ 一貫性のあるエラーハンドリング
- ✅ 共通のビジネスロジック

## 使用例

### grpcurlでの実行例

[grpcurl](https://github.com/fullstorydev/grpcurl)を使用してgRPC APIを呼び出すことができます。

```bash
# サービス一覧の確認
grpcurl -plaintext localhost:50051 list

# メソッド一覧の確認
grpcurl -plaintext localhost:50051 list todo.TodoService

# TODO作成
grpcurl -plaintext -d '{
  "title": "新しいタスク",
  "priority": "HIGH"
}' localhost:50051 todo.TodoService/CreateTodo

# TODO取得
grpcurl -plaintext -d '{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}' localhost:50051 todo.TodoService/GetTodo

# TODO一覧取得
grpcurl -plaintext -d '{
  "status": "TODO",
  "limit": 10
}' localhost:50051 todo.TodoService/ListTodos

# 統計情報取得
grpcurl -plaintext -d '{}' localhost:50051 todo.TodoService/GetStats
```

### Goクライアントでの実行例

```go
package main

import (
    "context"
    "log"
    
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    
    pb "github.com/isurugikeito/todo-app-backend/api/proto"
)

func main() {
    // 接続
    conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Fatalf("Failed to connect: %v", err)
    }
    defer conn.Close()
    
    // クライアント作成
    client := pb.NewTodoServiceClient(conn)
    
    // TODO作成
    resp, err := client.CreateTodo(context.Background(), &pb.CreateTodoRequest{
        Title:    "新しいタスク",
        Priority: pb.TodoPriority_HIGH,
    })
    if err != nil {
        log.Fatalf("Failed to create todo: %v", err)
    }
    
    log.Printf("Created TODO: %v", resp)
}
```

### grpcuiでの実行例

[grpcui](https://github.com/fullstorydev/grpcui)を使用して、ブラウザからgRPC APIを実行できます。

```bash
# grpcuiのインストール
go install github.com/fullstorydev/grpcui/cmd/grpcui@latest

# grpcuiの起動（開発環境でリフレクションが有効な場合）
grpcui -plaintext localhost:50051
```

ブラウザで `http://localhost:8080` にアクセスすると、Web UIからgRPC APIを実行できます。

## 起動方法

### 開発環境

```bash
# ビルド
make build-grpc

# 実行
make run-grpc

# または直接実行
go run cmd/grpc/main.go
```

### 環境変数

gRPCサーバーは以下の環境変数を使用します：

- `GRPC_PORT`: gRPCサーバーのポート番号（デフォルト: 50051）
- `DB_HOST`: データベースホスト（デフォルト: localhost）
- `DB_PORT`: データベースポート（デフォルト: 5432）
- `DB_USER`: データベースユーザー（デフォルト: postgres）
- `DB_PASSWORD`: データベースパスワード（デフォルト: postgres）
- `DB_NAME`: データベース名（デフォルト: todo_app）
- `LOG_LEVEL`: ログレベル（デフォルト: info）

## コード生成

Protocol Buffers定義を変更した場合は、以下のコマンドでコードを再生成します：

```bash
make proto-gen
```

または：

```bash
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    api/proto/*.proto
```

## REST API/GraphQL APIとの比較

| 項目 | REST API | GraphQL API | gRPC API |
|------|----------|-------------|----------|
| プロトコル | HTTP/JSON | HTTP/JSON | HTTP/2 + Protocol Buffers |
| エンドポイント | 複数 | 単一 | 単一 |
| データ形式 | JSON | JSON | バイナリ |
| 型安全性 | ランタイム | コンパイル時 | コンパイル時 |
| パフォーマンス | 中 | 中 | 高 |
| 学習曲線 | 低 | 中 | 中 |
| ブラウザ対応 | ✅ | ✅ | ❌（gRPC-Web必要） |
| ストリーミング | ❌ | ❌（Subscription） | ✅ |

## gRPCの利点

### 1. パフォーマンス
- バイナリプロトコルによる高速な通信
- HTTP/2による多重化とヘッダー圧縮
- 効率的なシリアライゼーション

### 2. 型安全性
- Protocol Buffersによる厳密な型定義
- コンパイル時の型チェック
- スキーマのバージョン管理

### 3. 言語非依存
- 様々なプログラミング言語でクライアント実装可能
- 自動生成されたコードの使用

### 4. ストリーミング
- サーバーストリーミング
- クライアントストリーミング
- 双方向ストリーミング

## 次のステップ

gRPC API実装が完了しました。今後の実装候補：

1. **gRPC-Web** - ブラウザからのアクセス対応
2. **ストリーミング** - リアルタイム更新機能
3. **認証・認可** - JWT統合
4. **インターセプター** - リクエスト/レスポンスのロギング、認証
5. **ヘルスチェック** - gRPC Health Checking Protocol
6. **メトリクス** - Prometheus統合
7. **ロードバランシング** - クライアント側ロードバランシング

## 参考リンク

- [gRPC公式ドキュメント](https://grpc.io/docs/)
- [Protocol Buffers公式ドキュメント](https://protobuf.dev/)
- [grpcurl](https://github.com/fullstorydev/grpcurl) - gRPCコマンドラインツール
- [grpcui](https://github.com/fullstorydev/grpcui) - gRPC Web UI

