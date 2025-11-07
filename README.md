# TODO App Backend

学習目的のTODO管理APIバックエンドアプリケーション。REST、GraphQL、gRPCの3つのAPI方式を実装し、それぞれの特性を比較・学習することを目的としています。

## 目的

- TODO管理API（CRUD + 一貫性のあるエラーハンドリング）を実装し、Swaggerで仕様化
- TODO APIをREST・GraphQL・gRPCで実装し比較記事を書く

## 技術スタック

### バックエンド
- **言語**: Go 1.25
- **アーキテクチャ**: クリーンアーキテクチャ
- **Webフレームワーク**: Echo v4
- **ORM**: GORM v2
- **データベース**: PostgreSQL 15+
- **マイグレーション**: golang-migrate/migrate
- **バリデーション**: go-playground/validator v10
- **ロギング**: Uber Zap
- **ホットリロード**: Air

### API実装
- **REST API**: Echo + Swaggo (OpenAPI 3.0)
- **GraphQL API**: gqlgen
- **gRPC API**: google.golang.org/grpc

### インフラ
- Docker / Docker Compose
- PostgreSQL (コンテナ)

## ディレクトリ構成

```
todo-app-backend/
├── cmd/                    # アプリケーションエントリーポイント
│   ├── rest/              # REST APIサーバー
│   ├── graphql/           # GraphQL APIサーバー
│   └── grpc/              # gRPC APIサーバー
├── internal/              # プライベートアプリケーションコード
│   ├── domain/            # ドメイン層
│   │   ├── entity/        # エンティティ
│   │   └── repository/    # リポジトリインターフェース
│   ├── usecase/           # ユースケース層（ビジネスロジック）
│   │   └── todo/
│   ├── infrastructure/    # インフラ層
│   │   ├── database/      # DB接続
│   │   └── repository/    # リポジトリ実装
│   ├── interface/         # プレゼンテーション層
│   │   ├── rest/          # RESTハンドラー
│   │   ├── graphql/       # GraphQLリゾルバー
│   │   └── grpc/          # gRPCサービス実装
│   └── pkg/               # 内部共通パッケージ
│       ├── errors/        # エラーハンドリング
│       ├── validator/     # バリデーション
│       └── logger/        # ロギング
├── api/                   # API定義
│   ├── openapi/           # OpenAPI/Swagger仕様書
│   ├── graphql/           # GraphQLスキーマ
│   └── proto/             # Protocol Buffers定義
├── db/                    # データベース関連
│   └── migrations/        # マイグレーションファイル
├── docs/                  # ドキュメント
├── scripts/               # スクリプト
├── docker-compose.yml     # Docker Compose設定
├── Dockerfile             # Dockerイメージ定義
├── .air.toml              # Air設定
├── Makefile               # タスク実行
└── README.md
```

## セットアップ

### 前提条件

- Go 1.25以上
- Docker & Docker Compose
- Make

### 1. リポジトリのクローン

```bash
git clone https://github.com/isurugikeito/todo-app-backend.git
cd todo-app-backend
```

### 2. 開発ツールのインストール

```bash
make setup
```

このコマンドで以下のツールがインストールされます:
- Air (ホットリロード)
- Swaggo (Swagger生成)
- golang-migrate (マイグレーション)
- protoc-gen-go / protoc-gen-go-grpc (gRPC)
- gqlgen (GraphQL)

### 3. 依存パッケージのインストール

```bash
make install
```

### 4. 環境変数の設定

`.env`ファイルを作成します（初回のみ）:

```bash
cp .env.example .env
```

`.env`ファイルでは以下の設定が可能です:
- **ポート番号**: REST_PORT, GRAPHQL_PORT, GRPC_PORT, POSTGRES_EXTERNAL_PORT, PGADMIN_EXTERNAL_PORT
- **データベース**: DB_USER, DB_PASSWORD, DB_NAME
- **ログレベル**: LOG_LEVEL (debug/info/warn/error)
- **CORS設定**: CORS_ALLOWED_ORIGINS

ポート番号の変更例:
```bash
# .env
REST_PORT=9000
GRAPHQL_PORT=9001
POSTGRES_EXTERNAL_PORT=5433
```

### 5. データベースの起動

```bash
make docker-up
```

### 6. マイグレーションの実行

```bash
make migrate-up
```

## 開発

### 開発環境の起動（推奨）

すべてをまとめて起動:

```bash
make dev
```

これにより以下が実行されます:
1. Dockerコンテナ起動
2. マイグレーション実行
3. Airでホットリロード起動

### 個別に起動

**REST APIサーバー（ホットリロード）:**
```bash
make air-rest
```

**REST APIサーバー（通常起動）:**
```bash
make run-rest
```

**GraphQL APIサーバー:**
```bash
make run-graphql
```

**gRPC APIサーバー:**
```bash
make run-grpc
```

### ビルド

**すべてのサーバーをビルド:**
```bash
make build
```

**個別ビルド:**
```bash
make build-rest
make build-graphql
make build-grpc
```

## データベース

### マイグレーション

**新しいマイグレーションファイルを作成:**
```bash
make migrate-create name=create_todos_table
```

**マイグレーションを実行:**
```bash
make migrate-up
```

**マイグレーションをロールバック:**
```bash
make migrate-down
```

**現在のマイグレーションバージョンを確認:**
```bash
make migrate-version
```

## API仕様書

### REST API (Swagger)

**Swagger仕様書を生成:**
```bash
make swagger
```

**Swagger UIにアクセス:**
```
http://localhost:8080/swagger/index.html
```

### GraphQL API

**GraphQL Playgroundにアクセス:**
```
http://localhost:8081/playground
```

**スキーマからコード生成:**
```bash
make graphql-gen
```

### gRPC API

**Protocol Buffersからコード生成:**
```bash
make proto-gen
```

## テスト

**すべてのテストを実行:**
```bash
make test
```

**カバレッジレポートを生成:**
```bash
make test-coverage
```

カバレッジレポートは `coverage.html` に出力されます。

## コード品質

**Linterを実行:**
```bash
make lint
```

**コードフォーマット:**
```bash
make fmt
```

## Docker

### Docker環境の構成

プロジェクトはDocker Composeで以下のサービスを提供します:

- **postgres**: PostgreSQL 15データベース (ポート: 5432)
- **app**: Goアプリケーション with Air (ポート: 8080, 8081, 50051)
- **pgadmin**: データベース管理UI（オプション、ポート: 5050）

### Docker コマンド

**コンテナを起動:**
```bash
make docker-up
```

**コンテナを停止:**
```bash
make docker-down
```

**ログを表示:**
```bash
make docker-logs
```

**コンテナを再ビルド:**
```bash
make docker-rebuild
```

**pgAdminを含めて起動（オプション）:**
```bash
docker-compose --profile tools up -d
```

### Air（ホットリロード）について

Airは自動的にコードの変更を検知してアプリケーションを再起動します。
- 設定ファイル: `.air.toml`
- ビルドログ: `tmp/build-errors.log`
- Go 1.25に対応した最新版（air-verse/air）を使用

### トラブルシューティング

**ポートが使用中の場合:**
```bash
# 既存のコンテナを確認
docker ps -a

# 競合するコンテナを停止
docker stop <container_id>
```

**ボリュームをクリーンアップ:**
```bash
docker-compose down -v
```

**完全にクリーンな状態から再起動:**
```bash
make clean
make docker-down
docker-compose down -v
make docker-up
```

## API エンドポイント

### REST API (ポート: 8080)

```
POST   /api/v1/todos          - TODO作成
GET    /api/v1/todos          - TODO一覧取得
GET    /api/v1/todos/:id      - TODO単一取得
PUT    /api/v1/todos/:id      - TODO更新
DELETE /api/v1/todos/:id      - TODO削除
GET    /api/v1/todos/stats    - 統計情報取得
```

### GraphQL API (ポート: 8081)

```
POST   /graphql               - GraphQLエンドポイント
GET    /playground            - GraphQL Playground
```

### gRPC API (ポート: 50051)

```
TodoService.CreateTodo
TodoService.GetTodo
TodoService.ListTodos
TodoService.UpdateTodo
TodoService.DeleteTodo
TodoService.GetStats
```

## ライセンス

このプロジェクトは学習目的で作成されています。

## ドキュメント

詳細なドキュメントは [docs](./docs) ディレクトリを参照してください:

- [要件定義書](./docs/requirements.md)
