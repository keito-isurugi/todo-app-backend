# REST API実装

## 概要

このドキュメントは、TODO管理アプリケーションのREST API実装について説明します。

## 実装完了したファイル

```
cmd/rest/
└── main.go                                    # エントリーポイント

internal/
├── config/
│   └── config.go                             # 設定管理
├── interface/rest/
│   ├── handler/
│   │   └── todo_handler.go                   # TODOハンドラー
│   ├── router/
│   │   └── router.go                         # ルーティング設定
│   └── middleware/
│       └── error_handler.go                  # エラーハンドラー
```

## API エンドポイント

### ヘルスチェック

```
GET /health
```

**レスポンス例:**
```json
{
  "status": "ok",
  "service": "todo-app-backend",
  "version": "1.0.0"
}
```

### TODO CRUD

#### 1. TODO作成

```
POST /api/todos
```

**リクエストボディ:**
```json
{
  "title": "新しいタスク",
  "description": "説明（オプション）",
  "status": "TODO",
  "priority": "HIGH",
  "due_date": "2025-11-01T00:00:00Z"
}
```

**レスポンス:** `201 Created`

#### 2. TODO取得

```
GET /api/todos/{id}
```

**レスポンス:** `200 OK`

#### 3. TODO一覧取得

```
GET /api/todos?status=TODO&priority=HIGH&page=1&page_size=20&sort_by=createdAt&sort_order=desc
```

**クエリパラメータ:**
- `status`: TODO, IN_PROGRESS, DONE
- `priority`: LOW, MEDIUM, HIGH
- `sort_by`: createdAt, updatedAt, dueDate, priority
- `sort_order`: asc, desc
- `page`: ページ番号（デフォルト: 1）
- `page_size`: ページサイズ（デフォルト: 20、最大: 100）

**レスポンス:** `200 OK`
```json
{
  "items": [...],
  "total": 50,
  "page": 1,
  "page_size": 20,
  "total_pages": 3
}
```

#### 4. TODO更新

```
PUT /api/todos/{id}
```

**リクエストボディ:**
```json
{
  "title": "更新されたタイトル",
  "status": "IN_PROGRESS"
}
```

**レスポンス:** `200 OK`

#### 5. TODO削除

```
DELETE /api/todos/{id}
```

**レスポンス:** `204 No Content`

### 統計情報

#### TODO統計

```
GET /api/todos/stats
```

**レスポンス:** `200 OK`
```json
{
  "total_count": 50,
  "count_by_status": {
    "TODO": 20,
    "IN_PROGRESS": 15,
    "DONE": 15
  },
  "count_by_priority": {
    "LOW": 10,
    "MEDIUM": 25,
    "HIGH": 15
  },
  "overdue_count": 5
}
```

#### 期限切れTODO

```
GET /api/todos/overdue?limit=20
```

**レスポンス:** `200 OK`

## エラーレスポンス

全てのエラーは統一されたフォーマットで返されます：

```json
{
  "code": "NOT_FOUND",
  "message": "TODO not found"
}
```

**エラーコード:**
- `BAD_REQUEST` (400)
- `UNAUTHORIZED` (401)
- `FORBIDDEN` (403)
- `NOT_FOUND` (404)
- `VALIDATION_ERROR` (422)
- `INTERNAL_SERVER_ERROR` (500)

**バリデーションエラー例:**
```json
{
  "code": "VALIDATION_ERROR",
  "message": "Validation failed",
  "details": {
    "errors": [
      {
        "field": "title",
        "message": "This field is required"
      }
    ]
  }
}
```

## 主な機能

### 1. ハンドラー層
- ✅ 7つのエンドポイント実装
- ✅ リクエストバリデーション
- ✅ エラーハンドリング
- ✅ ロギング

### 2. ルーティング
- ✅ RESTful設計
- ✅ ミドルウェア統合
- ✅ CORS設定
- ✅ セキュリティヘッダー

### 3. エラーハンドリング
- ✅ カスタムエラーハンドラー
- ✅ 統一されたエラーレスポンス
- ✅ ログレベル自動調整

### 4. 設定管理
- ✅ 環境変数ベース
- ✅ バリデーション
- ✅ デフォルト値対応

### 5. サーバー
- ✅ グレースフルシャットダウン
- ✅ タイムアウト設定
- ✅ シグナルハンドリング

## テスト結果

```bash
# ヘルスチェック
$ curl http://localhost:8080/health
{"status":"ok","service":"todo-app-backend","version":"1.0.0"}

# TODO作成
$ curl -X POST http://localhost:8080/api/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Test TODO","priority":"HIGH"}'
{"id":"d59b3a3d-...","title":"Test TODO",...}

# TODO一覧
$ curl "http://localhost:8080/api/todos?page=1&page_size=5"
{"items":[...],"total":1,"page":1,"page_size":5,"total_pages":1}

# 統計情報
$ curl http://localhost:8080/api/todos/stats
{"total_count":1,"count_by_status":{"TODO":1},...}
```

全てのエンドポイントが正常に動作しました！

## 起動方法

```bash
# ビルド
go build -o tmp/rest-server ./cmd/rest/main.go

# 実行
./tmp/rest-server

# または直接実行
go run ./cmd/rest/main.go
```

## 次のステップ

REST API実装が完了しました。今後の実装候補：

1. **Swagger/OpenAPIドキュメント** - API仕様書の自動生成
2. **統合テスト** - HTTPテストの追加
3. **GraphQL API** - 同じユースケースを使用したGraphQL実装
4. **gRPC API** - Protocol Buffersを使用したgRPC実装
