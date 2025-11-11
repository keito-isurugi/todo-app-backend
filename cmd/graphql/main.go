package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"

	"github.com/isurugikeito/todo-app-backend/internal/config"
	"github.com/isurugikeito/todo-app-backend/internal/infrastructure/database"
	"github.com/isurugikeito/todo-app-backend/internal/infrastructure/persistence"
	"github.com/isurugikeito/todo-app-backend/internal/interface/graphql"
	"github.com/isurugikeito/todo-app-backend/internal/usecase"
	"github.com/isurugikeito/todo-app-backend/pkg/logger"
)

func main() {
	// 設定読み込み
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// ロガー初期化
	if err := logger.Initialize(&logger.Config{
		Level:    cfg.Logger.Level,
		Encoding: cfg.Logger.Encoding,
		AppEnv:   cfg.App.Env,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting TODO App GraphQL API Server",
		zap.String("env", cfg.App.Env),
		zap.String("version", "1.0.0"),
	)

	// データベース接続
	db, err := database.NewConnection(&database.Config{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		Database:        cfg.Database.Database,
		SSLMode:         cfg.Database.SSLMode,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
		LogLevel:        cfg.Database.LogLevel,
	})
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	logger.Info("Connected to database successfully")

	// 依存性注入
	todoRepo := persistence.NewTodoRepository(db)
	todoUsecase := usecase.NewTodoUsecase(todoRepo)
	resolver := graphql.NewResolver(todoUsecase)

	// GraphQLスキーマとリゾルバーの設定
	executableSchema := graphql.NewExecutableSchema(graphql.Config{
		Resolvers: resolver,
	})

	// GraphQLハンドラー
	graphqlHandler := handler.NewDefaultServer(executableSchema)

	// Echoインスタンス作成
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	// ミドルウェア設定
	setupMiddleware(e, cfg.Server.CORSOrigins)

	// ヘルスチェック
	e.GET("/health", healthCheck)

	// GraphQL Playground（開発環境のみ）
	if cfg.App.Env == "development" {
		playgroundHandler := playground.Handler("GraphQL Playground", "/graphql")
		e.GET("/playground", func(c echo.Context) error {
			playgroundHandler.ServeHTTP(c.Response(), c.Request())
			return nil
		})
		logger.Info("GraphQL Playground available at /playground")
	}

	// GraphQLエンドポイント
	e.POST("/graphql", func(c echo.Context) error {
		graphqlHandler.ServeHTTP(c.Response(), c.Request())
		return nil
	})

	// サーバー起動（グレースフルシャットダウン対応）
	go func() {
		port := getEnv("GRAPHQL_PORT", "8081")
		addr := fmt.Sprintf(":%s", port)
		logger.Info("Starting HTTP server", zap.String("address", addr))

		// サーバー設定
		s := &http.Server{
			Addr:         addr,
			ReadTimeout:  cfg.Server.ReadTimeout,
			WriteTimeout: cfg.Server.WriteTimeout,
		}

		if err := e.StartServer(s); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// シグナル待機
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// グレースフルシャットダウン
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		logger.Error("Failed to shutdown server gracefully", zap.Error(err))
	}

	// データベース接続クローズ
	if err := database.Close(db); err != nil {
		logger.Error("Failed to close database connection", zap.Error(err))
	}

	logger.Info("Server stopped")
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

// healthCheck はヘルスチェックエンドポイント
func healthCheck(c echo.Context) error {
	return c.JSON(200, map[string]interface{}{
		"status":  "ok",
		"service": "todo-app-backend-graphql",
		"version": "1.0.0",
	})
}

// getEnv は環境変数を取得（デフォルト値あり）
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

