# TODO管理API 要件定義書

## 1. プロジェクト概要

### 1.1 目的
学習目的でTODO管理APIを実装し、REST・GraphQL・gRPCの3つのAPI方式を比較・評価する。

### 1.2 スコープ
- TODO項目の基本的なCRUD操作
- 一貫性のあるエラーハンドリング
- Swagger/OpenAPIによる仕様化
- 3つのAPI実装方式（REST、GraphQL、gRPC）

### 1.3 想定利用シーン
- フロントエンドアプリケーション（Web/Mobile）からのAPI呼び出し
- 個人利用のTODO管理

## 2. 機能要件

### 2.1 TODOエンティティ定義

| フィールド名 | 型 | 必須 | 説明 |
|------------|-----|------|------|
| id | string (UUID) | ○ | TODO項目の一意識別子（システム自動生成） |
| title | string | ○ | TODOのタイトル（1-100文字） |
| description | string | - | TODOの詳細説明（最大1000文字） |
| status | enum | ○ | ステータス: TODO, IN_PROGRESS, DONE |
| priority | enum | ○ | 優先度: LOW, MEDIUM, HIGH |
| dueDate | datetime | - | 期限日時（ISO 8601形式） |
| createdAt | datetime | ○ | 作成日時（システム自動生成） |
| updatedAt | datetime | ○ | 更新日時（システム自動更新） |

### 2.2 CRUD操作

#### 2.2.1 作成（Create）
- **機能**: 新しいTODO項目を作成
- **入力**: title, description（任意）, status, priority, dueDate（任意）
- **出力**: 作成されたTODO項目の全情報
- **バリデーション**:
  - titleは必須、1-100文字
  - descriptionは最大1000文字
  - statusは有効な値（TODO, IN_PROGRESS, DONE）
  - priorityは有効な値（LOW, MEDIUM, HIGH）
  - dueDateは現在時刻以降

#### 2.2.2 読み取り（Read）

**単一取得**
- **機能**: 指定したIDのTODO項目を取得
- **入力**: id
- **出力**: TODO項目の全情報
- **エラー**: 存在しないIDの場合はエラー

**一覧取得**
- **機能**: TODO項目の一覧を取得（フィルタリング・ソート対応）
- **入力**（すべて任意）:
  - status: ステータスでフィルタ
  - priority: 優先度でフィルタ
  - sortBy: ソート項目（createdAt, updatedAt, dueDate, priority）
  - sortOrder: ソート順（asc, desc）
  - limit: 取得件数（デフォルト: 20, 最大: 100）
  - offset: スキップ件数（ページネーション用）
- **出力**: TODO項目の配列と総件数

#### 2.2.3 更新（Update）
- **機能**: 既存のTODO項目を更新
- **入力**: id, 更新する任意のフィールド
- **出力**: 更新されたTODO項目の全情報
- **バリデーション**: 作成時と同様
- **エラー**: 存在しないIDの場合はエラー

#### 2.2.4 削除（Delete）
- **機能**: 指定したIDのTODO項目を削除
- **入力**: id
- **出力**: 削除成功メッセージ
- **エラー**: 存在しないIDの場合はエラー

### 2.3 追加機能（オプション）

#### 2.3.1 ステータス一括更新
- **機能**: 複数のTODO項目のステータスを一括変更
- **入力**: ids（配列）, 新しいstatus
- **出力**: 更新件数

#### 2.3.2 統計情報取得
- **機能**: TODOの統計情報を取得
- **出力**:
  - 総TODO数
  - ステータス別件数
  - 優先度別件数
  - 期限切れTODO数

## 3. 非機能要件

### 3.1 パフォーマンス
- レスポンスタイム: 95%のリクエストが200ms以内
- 同時接続: 100リクエスト/秒に対応

### 3.2 可用性
- 開発環境のため高可用性は不要
- 基本的なエラーハンドリングとログ出力

### 3.3 セキュリティ
- 入力バリデーション
- SQLインジェクション対策
- XSS対策（適切なエスケープ処理）
- 認証・認可は今回のスコープ外（将来的な拡張として検討）

### 3.4 保守性
- クリーンアーキテクチャの採用
- 各API方式で共通のビジネスロジック層を使用
- 単体テストカバレッジ80%以上
- 統合テストの実装

## 4. エラーハンドリング

### 4.1 エラーレスポンス形式

すべてのエラーは以下の統一形式で返却する:

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "ユーザー向けエラーメッセージ",
    "details": [
      {
        "field": "フィールド名",
        "message": "詳細なエラー内容"
      }
    ],
    "timestamp": "2025-10-30T12:00:00Z",
    "requestId": "uuid"
  }
}
```

### 4.2 エラーコード定義

| エラーコード | HTTPステータス | 説明 |
|------------|---------------|------|
| VALIDATION_ERROR | 400 | 入力バリデーションエラー |
| NOT_FOUND | 404 | リソースが見つからない |
| INTERNAL_ERROR | 500 | サーバー内部エラー |
| BAD_REQUEST | 400 | 不正なリクエスト |
| CONFLICT | 409 | リソースの競合 |

### 4.3 バリデーションエラー詳細

各フィールドのバリデーションエラーは `details` 配列に含める:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "入力データが不正です",
    "details": [
      {
        "field": "title",
        "message": "タイトルは1文字以上100文字以内で入力してください"
      },
      {
        "field": "dueDate",
        "message": "期限日時は現在時刻以降を指定してください"
      }
    ]
  }
}
```

## 5. API方式別の実装方針

### 5.1 REST API
- **エンドポイント設計**: リソース指向
- **HTTPメソッド**: GET, POST, PUT/PATCH, DELETE
- **仕様書**: OpenAPI 3.0 (Swagger)
- **フォーマット**: JSON

#### エンドポイント一覧
```
POST   /api/v1/todos          - TODO作成
GET    /api/v1/todos          - TODO一覧取得
GET    /api/v1/todos/:id      - TODO単一取得
PUT    /api/v1/todos/:id      - TODO更新
DELETE /api/v1/todos/:id      - TODO削除
GET    /api/v1/todos/stats    - 統計情報取得
```

### 5.2 GraphQL API
- **エンドポイント**: 単一エンドポイント `/graphql`
- **スキーマ定義**: GraphQL Schema Definition Language
- **特徴**:
  - 必要なフィールドのみ取得可能
  - 複数リソースを1回のリクエストで取得
  - Mutation/Queryの明確な分離

#### 主要な操作
```graphql
# Query
todos(filter: TodoFilter, sort: SortInput, pagination: PaginationInput): TodoConnection
todo(id: ID!): Todo
todoStats: TodoStats

# Mutation
createTodo(input: CreateTodoInput!): Todo
updateTodo(id: ID!, input: UpdateTodoInput!): Todo
deleteTodo(id: ID!): DeleteResult
```

### 5.3 gRPC API
- **プロトコル**: Protocol Buffers (proto3)
- **特徴**:
  - 型安全な通信
  - 高速なバイナリプロトコル
  - ストリーミング対応（将来的な拡張として）

#### サービス定義概要
```protobuf
service TodoService {
  rpc CreateTodo(CreateTodoRequest) returns (TodoResponse);
  rpc GetTodo(GetTodoRequest) returns (TodoResponse);
  rpc ListTodos(ListTodosRequest) returns (ListTodosResponse);
  rpc UpdateTodo(UpdateTodoRequest) returns (TodoResponse);
  rpc DeleteTodo(DeleteTodoRequest) returns (DeleteResponse);
  rpc GetStats(GetStatsRequest) returns (StatsResponse);
}
```

## 6. 技術スタック

### 6.1 バックエンド
- **言語**: Go 1.25
- **アーキテクチャ**: クリーンアーキテクチャ
  - Presentation Layer (Handlers/Controllers)
  - Use Case Layer (Business Logic)
  - Domain Layer (Entities)
  - Infrastructure Layer (DB, External Services)
- **Webフレームワーク**: [Echo v4](https://echo.labstack.com/)
  - REST API
  - GraphQL API（Echoをベースに実装）
  - gRPC Gateway（オプション: gRPCをRESTとして公開）
- **GraphQL**: [gqlgen](https://github.com/99designs/gqlgen)
- **gRPC**: [google.golang.org/grpc](https://grpc.io/docs/languages/go/)
- **データベース**: PostgreSQL 15+
- **ORM/データベース接続**: [GORM v2](https://gorm.io/)
  - PostgreSQLドライバー（gorm.io/driver/postgres）
  - 自動マイグレーション機能（開発用）
  - トランザクション管理
  - プリロード、アソシエーション対応

### 6.2 データベースマイグレーション
- **マイグレーションツール**: [golang-migrate/migrate](https://github.com/golang-migrate/migrate)
  - CLIツールとしても使用可能
  - Up/Downマイグレーションのサポート
  - バージョン管理機能
  - 本番環境での安全なスキーマ変更
- **開発環境**: GORM AutoMigrateも併用可能（開発時の迅速な反復用）

**GORMとgolang-migrateの併用アプローチ**:
- **開発フェーズ**: GORM AutoMigrateで迅速にスキーマ変更
- **本番リリース**: golang-migrateで明示的なマイグレーションファイルを作成
- GORM構造体タグでテーブル定義、migrate CLIでバージョン管理

### 6.3 開発ツール
- **ホットリロード**: [Air](https://github.com/cosmtrek/air)
  - ファイル変更時に自動ビルド・再起動
  - `.air.toml` で設定管理
- **API仕様書**:
  - REST: [Swaggo](https://github.com/swaggo/swag) - Swagger/OpenAPI自動生成（Echo対応）
  - GraphQL: GraphQL Playground (gqlgen組み込み)
  - gRPC: [grpcui](https://github.com/fullstorydev/grpcui) - gRPC Web UI
- **バリデーション**: [go-playground/validator v10](https://github.com/go-playground/validator)
  - 構造体タグベースのバリデーション
  - カスタムバリデータ定義可能
  - Echoとの統合が容易
- **環境変数管理**: [godotenv](https://github.com/joho/godotenv)
  - シンプルな.env読み込み
  - 環境別設定ファイル対応
- **ロギング**: [Uber Zap](https://github.com/uber-go/zap)
  - 高速な構造化ログ
  - 開発/本番環境で異なるログフォーマット
  - Echoミドルウェアとして統合
- **テスト**:
  - 標準の `testing` パッケージ
  - [testify](https://github.com/stretchr/testify) - アサーションとモック
  - [gomock](https://github.com/golang/mock) - モック生成
  - [sqlmock](https://github.com/DATA-DOG/go-sqlmock) - SQLモック
- **リント/フォーマット**:
  - [golangci-lint](https://github.com/golangci/golangci-lint) - 複数のLinterを統合
  - `gofmt` / `goimports` - コードフォーマット

### 6.4 その他の有用なライブラリ
- **UUID生成**: [google/uuid](https://github.com/google/uuid)
- **日時処理**: 標準の `time` パッケージ
- **JSON処理**: 標準の `encoding/json` / [jsoniter](https://github.com/json-iterator/go)（高速版）
- **HTTPクライアント**: 標準の `net/http` / [resty](https://github.com/go-resty/resty)（テスト用）
- **エラーハンドリング**:
  - [pkg/errors](https://github.com/pkg/errors) - スタックトレース付きエラー
  - Go 1.13+ の標準 `errors` パッケージ
- **依存性注入**:
  - [wire](https://github.com/google/wire) - コンパイル時DI
  - [fx](https://github.com/uber-go/fx) - ランタイムDI（オプション）
- **Protocol Buffers**:
  - [protoc](https://grpc.io/docs/protoc-installation/) - コンパイラ
  - [protoc-gen-go](https://github.com/golang/protobuf) - Go用プラグイン
  - [protoc-gen-go-grpc](https://grpc.io/docs/languages/go/quickstart/) - gRPC用プラグイン

### 6.5 インフラ（開発環境）
- **コンテナ**: Docker / Docker Compose
- **構成**:
  - PostgreSQL コンテナ
  - Goアプリケーション コンテナ（ホットリロード対応）
  - pgAdmin / Adminer（DB管理ツール・オプション）
- **ボリューム**:
  - データベース永続化
  - Goモジュールキャッシュ（ビルド高速化）

### 6.6 ディレクトリ構成（クリーンアーキテクチャ）

```
todo-app-backend/
├── cmd/
│   ├── rest/           # RESTサーバーエントリーポイント
│   ├── graphql/        # GraphQLサーバーエントリーポイント
│   └── grpc/           # gRPCサーバーエントリーポイント
├── internal/
│   ├── domain/         # ドメイン層（エンティティ、リポジトリインターフェース）
│   │   ├── entity/
│   │   └── repository/
│   ├── usecase/        # ユースケース層（ビジネスロジック）
│   │   └── todo/
│   ├── infrastructure/ # インフラ層（DB実装、外部サービス）
│   │   ├── database/
│   │   └── repository/
│   ├── interface/      # プレゼンテーション層
│   │   ├── rest/       # RESTハンドラー
│   │   ├── graphql/    # GraphQLリゾルバー
│   │   └── grpc/       # gRPCサービス実装
│   └── pkg/            # 共通パッケージ
│       ├── errors/     # エラーハンドリング
│       ├── validator/  # バリデーション
│       └── logger/     # ロギング
├── api/
│   ├── openapi/        # OpenAPI仕様書
│   ├── graphql/        # GraphQLスキーマ
│   └── proto/          # Protocol Buffers定義
├── db/
│   └── migrations/     # マイグレーションファイル
├── docs/               # ドキュメント
├── scripts/            # ビルド・デプロイスクリプト
├── docker-compose.yml
├── Dockerfile
├── .air.toml           # Air設定ファイル
├── go.mod
├── go.sum
├── Makefile            # タスク実行用
└── README.md
```

## 7. 実装フェーズ

### Phase 1: 基盤構築
- プロジェクトセットアップ
- データベーススキーマ設計・構築
- 共通のビジネスロジック層実装
- エラーハンドリング機構

### Phase 2: REST API実装
- エンドポイント実装
- Swagger仕様書作成
- バリデーション実装
- テスト作成

### Phase 3: GraphQL API実装
- スキーマ定義
- リゾルバー実装
- GraphQL Playground設定
- テスト作成

### Phase 4: gRPC API実装
- Protocol Buffers定義
- サービス実装
- クライアントサンプル作成
- テスト作成

### Phase 5: 比較・ドキュメント作成
- パフォーマンス測定
- 各API方式の比較分析
- 技術記事執筆

## 8. 成果物

1. 動作するTODO管理API（3方式）
2. OpenAPI仕様書（REST）
3. GraphQLスキーマドキュメント
4. Protocol Buffers定義ファイル
5. 各APIの使用方法ドキュメント
6. テストコード
7. 比較分析記事

## 9. 比較評価の観点

技術記事執筆のために以下の観点で比較を行う:

### 9.1 開発体験
- 実装の容易さ
- 型安全性
- ツールサポート
- ドキュメント生成

### 9.2 パフォーマンス
- レスポンスタイム
- ペイロードサイズ
- ネットワーク効率

### 9.3 使いやすさ
- クライアント実装の容易さ
- 柔軟性
- エラーハンドリング
- デバッグのしやすさ

### 9.4 ユースケース適性
- 単純なCRUD
- 複雑なクエリ
- リアルタイム通信（将来的な拡張）
- モバイルアプリとの連携

## 10. 付録

### 10.1 参考リンク
- OpenAPI Specification: https://swagger.io/specification/
- GraphQL Specification: https://graphql.org/
- gRPC Documentation: https://grpc.io/docs/

### 10.2 今後の拡張案
- 認証・認可機能（JWT）
- タグ機能
- カテゴリ分類
- リマインダー機能
- ファイル添付機能
- WebSocket/Server-Sent Eventsによるリアルタイム更新
- レート制限
- キャッシング戦略
