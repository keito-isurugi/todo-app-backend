package router

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/isurugikeito/todo-app-backend/internal/interface/rest/handler"
	"github.com/isurugikeito/todo-app-backend/pkg/logger"
)

// SetupRoutes はルーティングを設定
func SetupRoutes(e *echo.Echo, todoHandler *handler.TodoHandler, corsOrigins []string) {
	// ミドルウェア設定
	setupMiddleware(e, corsOrigins)

	// ヘルスチェック
	e.GET("/health", healthCheck)

	// APIルートグループ
	api := e.Group("/api")

	// TODOルート
	setupTodoRoutes(api, todoHandler)
}

// setupMiddleware はミドルウェアを設定
func setupMiddleware(e *echo.Echo, corsOrigins []string) {
	// リカバリーミドルウェア（パニック対策）
	e.Use(logger.Recovery())

	// リクエストロギングミドルウェア
	e.Use(logger.RequestLogger())

	// CORS設定
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: corsOrigins,
		AllowMethods: []string{
			echo.GET,
			echo.POST,
			echo.PUT,
			echo.DELETE,
			echo.OPTIONS,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
		},
		ExposeHeaders: []string{
			echo.HeaderContentLength,
		},
		AllowCredentials: true,
		MaxAge:           3600,
	}))

	// リクエストID生成
	e.Use(middleware.RequestID())

	// セキュリティヘッダー
	e.Use(middleware.SecureWithConfig(middleware.SecureConfig{
		XSSProtection:         "1; mode=block",
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "SAMEORIGIN",
		HSTSMaxAge:            31536000,
		ContentSecurityPolicy: "default-src 'self'",
	}))

	// Gzip圧縮
	e.Use(middleware.GzipWithConfig(middleware.GzipConfig{
		Level: 5,
	}))
}

// setupTodoRoutes はTODO関連のルートを設定
func setupTodoRoutes(g *echo.Group, h *handler.TodoHandler) {
	todos := g.Group("/todos")

	// 統計情報（/todos/statsが先でないと/todos/:idにマッチしてしまう）
	todos.GET("/stats", h.GetTodoStats)

	// 期限切れTODO
	todos.GET("/overdue", h.GetOverdueTodos)

	// CRUD操作
	todos.POST("", h.CreateTodo)
	todos.GET("", h.ListTodos)
	todos.GET("/:id", h.GetTodo)
	todos.PUT("/:id", h.UpdateTodo)
	todos.DELETE("/:id", h.DeleteTodo)
}

// healthCheck はヘルスチェックエンドポイント
func healthCheck(c echo.Context) error {
	return c.JSON(200, map[string]interface{}{
		"status":  "ok",
		"service": "todo-app-backend",
		"version": "1.0.0",
	})
}
