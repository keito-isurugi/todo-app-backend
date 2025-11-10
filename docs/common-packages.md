# 共通パッケージの実装

## 概要

このドキュメントは、TODO管理アプリケーションの共通パッケージの実装について説明します。共通パッケージは、アプリケーション全体で使用される横断的な機能を提供します。

## ディレクトリ構成

```
pkg/
├── errors/
│   ├── errors.go              # カスタムエラー定義
│   ├── errors_test.go         # エラーのテスト
│   └── domain_errors.go       # ドメインエラー変換
├── logger/
│   ├── logger.go              # Zapロガー設定
│   └── middleware.go          # ロギングミドルウェア
└── validator/
    ├── validator.go           # カスタムバリデーター
    └── validator_test.go      # バリデーターのテスト
```

## パッケージ詳細

### 1. エラーパッケージ（pkg/errors）

#### 概要

アプリケーション全体で統一されたエラーハンドリングを提供します。

#### 主要コンポーネント

##### ErrorCode

エラーコードを表す型です。

```go
type ErrorCode string

const (
    // クライアントエラー（4xx）
    ErrCodeBadRequest       ErrorCode = "BAD_REQUEST"
    ErrCodeUnauthorized     ErrorCode = "UNAUTHORIZED"
    ErrCodeForbidden        ErrorCode = "FORBIDDEN"
    ErrCodeNotFound         ErrorCode = "NOT_FOUND"
    ErrCodeConflict         ErrorCode = "CONFLICT"
    ErrCodeValidation       ErrorCode = "VALIDATION_ERROR"
    ErrCodeUnprocessable    ErrorCode = "UNPROCESSABLE_ENTITY"

    // サーバーエラー（5xx）
    ErrCodeInternal         ErrorCode = "INTERNAL_SERVER_ERROR"
    ErrCodeNotImplemented   ErrorCode = "NOT_IMPLEMENTED"
    ErrCodeServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"
)
```

##### AppError

アプリケーション固有のエラー型です。

```go
type AppError struct {
    Code       ErrorCode              `json:"code"`
    Message    string                 `json:"message"`
    Details    map[string]interface{} `json:"details,omitempty"`
    Err        error                  `json:"-"` // 元のエラー
    StatusCode int                    `json:"-"` // HTTPステータスコード
}
```

**メソッド：**

- `Error() string` - errorインターフェースの実装
- `Unwrap() error` - 元のエラーを返す（errors.Unwrap対応）
- `WithError(err error) *AppError` - 元のエラーを設定
- `WithDetails(details map[string]interface{}) *AppError` - 詳細情報を設定

**使用例：**

```go
// エラーの作成
err := errors.NewNotFoundError("TODO not found")

// 元のエラーを追加
err = err.WithError(domainErr)

// 詳細情報を追加
err = err.WithDetails(map[string]interface{}{
    "id": "123e4567-e89b-12d3-a456-426614174000",
})
```

##### 事前定義されたエラー

便利なヘルパー関数を提供しています。

```go
// 400 Bad Request
NewBadRequestError(message string) *AppError

// 401 Unauthorized
NewUnauthorizedError(message string) *AppError

// 403 Forbidden
NewForbiddenError(message string) *AppError

// 404 Not Found
NewNotFoundError(message string) *AppError

// 409 Conflict
NewConflictError(message string) *AppError

// 422 Unprocessable Entity (Validation Error)
NewValidationError(message string) *AppError

// 500 Internal Server Error
NewInternalError(message string) *AppError

// 501 Not Implemented
NewNotImplementedError(message string) *AppError

// 503 Service Unavailable
NewServiceUnavailableError(message string) *AppError
```

##### ヘルパー関数

**GetStatusCode**

エラーからHTTPステータスコードを取得します。

```go
statusCode := errors.GetStatusCode(err)
// AppErrorの場合: err.StatusCode
// それ以外: 500
// nil: 200
```

**GetErrorResponse**

APIレスポンス用のエラー構造体を作成します。

```go
response := errors.GetErrorResponse(err)
// {
//   "code": "NOT_FOUND",
//   "message": "TODO not found",
//   "details": {...} // オプション
// }
```

#### ドメインエラー変換

**ConvertDomainError**

ドメイン層のエラーをAppErrorに変換します。

```go
func ConvertDomainError(err error) *AppError
```

**変換マッピング：**

| ドメインエラー | AppError | HTTPステータス |
|--------------|----------|---------------|
| `entity.ErrTodoNotFound` | `NewNotFoundError` | 404 |
| `entity.ErrTitleRequired` | `NewValidationError` | 422 |
| `entity.ErrTitleTooLong` | `NewValidationError` | 422 |
| `entity.ErrDescriptionTooLong` | `NewValidationError` | 422 |
| `entity.ErrInvalidStatus` | `NewValidationError` | 422 |
| `entity.ErrInvalidPriority` | `NewValidationError` | 422 |
| その他 | `NewInternalError` | 500 |

**使用例：**

```go
// ユースケース層でドメインエラーが発生
todo, err := u.todoRepo.FindByID(ctx, id)
if err != nil {
    // ドメインエラーをAppErrorに変換
    return nil, errors.ConvertDomainError(err)
}
```

#### テスト

**テストケース：** 全17テスト、全てパス

- `TestNewAppError` - AppError作成
- `TestAppError_Error` - Error()メソッド
- `TestAppError_WithError` - WithError()メソッド
- `TestAppError_WithDetails` - WithDetails()メソッド
- `TestPreDefinedErrors` - 事前定義されたエラー（9種類）
- `TestGetStatusCode` - ステータスコード取得（4パターン）
- `TestGetErrorResponse` - エラーレスポンス生成（4パターン）

### 2. ロガーパッケージ（pkg/logger）

#### 概要

Zapを使用した構造化ロギングを提供します。

#### 主要コンポーネント

##### Config

ロガーの設定を保持します。

```go
type Config struct {
    Level    string // debug, info, warn, error
    Encoding string // json, console
    AppEnv   string // development, production
}
```

##### Initialize

グローバルロガーを初期化します。

```go
func Initialize(cfg *Config) error
```

**使用例：**

```go
cfg := &logger.Config{
    Level:    "info",
    Encoding: "json",
    AppEnv:   "production",
}

if err := logger.Initialize(cfg); err != nil {
    log.Fatal(err)
}
defer logger.Sync()
```

**環境別設定：**

| 設定項目 | Development | Production |
|---------|-------------|------------|
| エンコーディング | console | json |
| ログレベル表示 | カラー表示 | 小文字 |
| タイムスタンプキー | "time" | "timestamp" |
| メッセージキー | "msg" | "message" |
| 時刻フォーマット | ISO8601 | ISO8601 |

##### ラッパー関数

便利なヘルパー関数を提供します。

```go
// デバッグレベル
logger.Debug("debug message", zap.String("key", "value"))

// 情報レベル
logger.Info("info message", zap.Int("count", 10))

// 警告レベル
logger.Warn("warning message", zap.Error(err))

// エラーレベル
logger.Error("error occurred", zap.String("id", id))

// 致命的エラー（プロセス終了）
logger.Fatal("fatal error", zap.Error(err))

// パニック（パニック発生）
logger.Panic("panic", zap.String("reason", "critical"))

// フィールド付きロガー作成
contextLogger := logger.With(
    zap.String("request_id", requestID),
    zap.String("user_id", userID),
)
contextLogger.Info("user action")
```

#### ミドルウェア

##### RequestLogger

HTTPリクエストをロギングするEchoミドルウェアです。

```go
func RequestLogger() echo.MiddlewareFunc
```

**ログに含まれる情報：**

- `method` - HTTPメソッド
- `path` - リクエストパス
- `query` - クエリパラメータ
- `status` - レスポンスステータスコード
- `size` - レスポンスサイズ
- `ip` - クライアントIP
- `user_agent` - ユーザーエージェント
- `latency` - 処理時間
- `error` - エラー（存在する場合）

**ログレベル：**

- 2xx, 3xx: Info
- 4xx: Warn
- 5xx: Error

**使用例：**

```go
e := echo.New()
e.Use(logger.RequestLogger())
```

**ログ出力例（Development）：**

```
2025-10-30T23:30:00.123+09:00  INFO  HTTP request completed
  method: GET
  path: /api/todos
  status: 200
  latency: 15ms
  ip: 127.0.0.1
```

**ログ出力例（Production）：**

```json
{
  "timestamp": "2025-10-30T14:30:00.123Z",
  "level": "info",
  "message": "HTTP request completed",
  "method": "GET",
  "path": "/api/todos",
  "status": 200,
  "size": 1234,
  "ip": "127.0.0.1",
  "user_agent": "Mozilla/5.0...",
  "latency": 0.015
}
```

##### Recovery

パニックをキャッチしてログに記録するEchoミドルウェアです。

```go
func Recovery() echo.MiddlewareFunc
```

**使用例：**

```go
e := echo.New()
e.Use(logger.Recovery())
```

**パニック時のログ：**

```json
{
  "level": "error",
  "message": "Panic recovered",
  "method": "GET",
  "path": "/api/todos/123",
  "panic": "runtime error: index out of range",
  "stacktrace": "goroutine 1 [running]:\n..."
}
```

### 3. バリデーターパッケージ（pkg/validator）

#### 概要

go-playground/validatorをEcho用にラップし、使いやすくします。

#### 主要コンポーネント

##### CustomValidator

Echo用のカスタムバリデーターです。

```go
type CustomValidator struct {
    validator *validator.Validate
}
```

**作成：**

```go
v := validator.NewValidator()
```

**Echoへの設定：**

```go
e := echo.New()
e.Validator = validator.NewValidator()
```

**特徴：**

- JSONタグからフィールド名を自動取得
- エラーメッセージの自動整形
- 構造化されたバリデーションエラー

##### ValidationError

単一のバリデーションエラーです。

```go
type ValidationError struct {
    Field   string `json:"field"`
    Message string `json:"message"`
}
```

##### ValidationErrors

複数のバリデーションエラーです。

```go
type ValidationErrors struct {
    Errors []ValidationError `json:"errors"`
}
```

**Error()メソッド：**

```go
err := ValidationErrors{
    Errors: []ValidationError{
        {Field: "title", Message: "This field is required"},
        {Field: "email", Message: "Must be a valid email address"},
    },
}

fmt.Println(err.Error())
// "title: This field is required; email: Must be a valid email address"
```

#### サポートされているバリデーションタグ

| タグ | 説明 | エラーメッセージ例 |
|-----|------|-----------------|
| `required` | 必須フィールド | "This field is required" |
| `min=3` | 最小長 | "Must be at least 3 characters" |
| `max=100` | 最大長 | "Must be at most 100 characters" |
| `email` | メールアドレス | "Must be a valid email address" |
| `url` | URL | "Must be a valid URL" |
| `oneof=A B C` | いずれかの値 | "Must be one of: A B C" |
| `uuid` | UUID | "Must be a valid UUID" |
| `numeric` | 数値 | "Must be a numeric value" |
| `alpha` | アルファベット | "Must contain only alphabetic characters" |
| `alphanum` | 英数字 | "Must contain only alphanumeric characters" |
| `len=10` | 固定長 | "Must be exactly 10 characters" |
| `gt=0` | より大きい | "Must be greater than 0" |
| `gte=1` | 以上 | "Must be greater than or equal to 1" |
| `lt=100` | より小さい | "Must be less than 100" |
| `lte=99` | 以下 | "Must be less than or equal to 99" |

#### 使用例

**DTOへのバリデーションタグ追加：**

```go
type CreateTodoInput struct {
    Title       string   `json:"title" validate:"required,min=1,max=100"`
    Description *string  `json:"description" validate:"omitempty,max=1000"`
    Status      *string  `json:"status" validate:"omitempty,oneof=TODO IN_PROGRESS DONE"`
    Priority    *string  `json:"priority" validate:"omitempty,oneof=LOW MEDIUM HIGH"`
}
```

**Echoハンドラーでの使用：**

```go
func (h *TodoHandler) CreateTodo(c echo.Context) error {
    var input dto.CreateTodoInput

    // バインド
    if err := c.Bind(&input); err != nil {
        return c.JSON(400, map[string]string{"error": "Invalid request"})
    }

    // バリデーション
    if err := c.Validate(&input); err != nil {
        // ValidationErrorsを取得
        validationErrs, ok := validator.GetValidationErrors(err)
        if ok {
            return c.JSON(422, map[string]interface{}{
                "code": "VALIDATION_ERROR",
                "errors": validationErrs,
            })
        }
        return c.JSON(400, map[string]string{"error": err.Error()})
    }

    // ユースケース実行
    output, err := h.todoUsecase.CreateTodo(c.Request().Context(), &input)
    if err != nil {
        return handleError(c, err)
    }

    return c.JSON(201, output)
}
```

**バリデーションエラーのレスポンス例：**

```json
{
  "code": "VALIDATION_ERROR",
  "errors": [
    {
      "field": "title",
      "message": "This field is required"
    },
    {
      "field": "status",
      "message": "Must be one of: TODO IN_PROGRESS DONE"
    }
  ]
}
```

#### テスト

**テストケース：** 全15テスト、全てパス

- `TestNewValidator` - バリデーター作成
- `TestCustomValidator_Validate` - バリデーション実行（10パターン）
  - 有効な構造体
  - 必須フィールド欠落
  - 無効なメール
  - 最小長違反
  - 最大長違反
  - oneof違反
  - 複数エラー
  - オプションフィールド（3パターン）
- `TestValidationErrors_Error` - Error()メソッド
- `TestGetValidationErrors` - エラー抽出（3パターン）

## 統合例

### アプリケーション初期化

```go
func main() {
    // ロガー初期化
    loggerCfg := &logger.Config{
        Level:    os.Getenv("LOG_LEVEL"),
        Encoding: os.Getenv("LOG_ENCODING"),
        AppEnv:   os.Getenv("APP_ENV"),
    }
    if err := logger.Initialize(loggerCfg); err != nil {
        log.Fatal(err)
    }
    defer logger.Sync()

    // Echo初期化
    e := echo.New()

    // バリデーター設定
    e.Validator = validator.NewValidator()

    // ミドルウェア設定
    e.Use(logger.Recovery())
    e.Use(logger.RequestLogger())
    e.Use(middleware.CORS())

    // エラーハンドラー設定
    e.HTTPErrorHandler = customErrorHandler

    // ルーティング
    setupRoutes(e)

    // サーバー起動
    logger.Info("Starting server", zap.String("port", "8080"))
    if err := e.Start(":8080"); err != nil {
        logger.Fatal("Server failed", zap.Error(err))
    }
}
```

### カスタムエラーハンドラー

```go
func customErrorHandler(err error, c echo.Context) {
    // デフォルトは500エラー
    code := errors.GetStatusCode(err)

    // エラーレスポンス作成
    response := errors.GetErrorResponse(err)

    // ログ出力
    logger.Error("Request error",
        zap.Int("status", code),
        zap.String("path", c.Request().URL.Path),
        zap.Error(err),
    )

    // レスポンス送信
    if !c.Response().Committed {
        if c.Request().Method == http.MethodHead {
            c.NoContent(code)
        } else {
            c.JSON(code, response)
        }
    }
}
```

### ハンドラーでの使用例

```go
func (h *TodoHandler) GetTodo(c echo.Context) error {
    // パラメータ取得
    idStr := c.Param("id")
    id, err := uuid.Parse(idStr)
    if err != nil {
        return errors.NewBadRequestError("Invalid TODO ID format")
    }

    // ユースケース実行
    output, err := h.todoUsecase.GetTodo(c.Request().Context(), id)
    if err != nil {
        // ドメインエラーをAppErrorに変換
        return errors.ConvertDomainError(err)
    }

    // 成功レスポンス
    logger.Info("TODO retrieved successfully", zap.String("id", id.String()))
    return c.JSON(http.StatusOK, output)
}
```

## まとめ

共通パッケージの実装により、以下が実現されました：

### エラーパッケージ
✅ 統一されたエラーハンドリング
✅ HTTPステータスコードの自動マッピング
✅ ドメインエラーの自動変換
✅ 構造化されたエラーレスポンス
✅ 包括的なテスト（全17テスト、全てパス）

### ロガーパッケージ
✅ Zapによる構造化ロギング
✅ 環境別設定（Development/Production）
✅ HTTPリクエストロギングミドルウェア
✅ パニックリカバリーミドルウェア
✅ 便利なラッパー関数

### バリデーターパッケージ
✅ go-playground/validatorの統合
✅ JSONタグからのフィールド名自動取得
✅ 分かりやすいエラーメッセージ
✅ 構造化されたバリデーションエラー
✅ 包括的なテスト（全15テスト、全てパス）

次のステップとして、以下の実装が可能です：

1. **REST API層の実装** - Echoハンドラー、ルーティング、Swagger
2. **GraphQL API層の実装** - gqlgenスキーマ、リゾルバ
3. **gRPC API層の実装** - Protocol Buffers、サービス実装
