package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/isurugikeito/todo-app-backend/internal/config"
	"github.com/isurugikeito/todo-app-backend/internal/infrastructure/database"
	"github.com/isurugikeito/todo-app-backend/internal/infrastructure/persistence"
	"github.com/isurugikeito/todo-app-backend/internal/interface/rest/handler"
	"github.com/isurugikeito/todo-app-backend/internal/interface/rest/middleware"
	"github.com/isurugikeito/todo-app-backend/internal/interface/rest/router"
	"github.com/isurugikeito/todo-app-backend/internal/usecase"
	"github.com/isurugikeito/todo-app-backend/pkg/logger"
	"github.com/isurugikeito/todo-app-backend/pkg/validator"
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

	logger.Info("Starting TODO App REST API Server",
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
	todoHandler := handler.NewTodoHandler(todoUsecase)

	// Echoインスタンス作成
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	// バリデーター設定
	e.Validator = validator.NewValidator()

	// カスタムエラーハンドラー設定
	e.HTTPErrorHandler = middleware.CustomErrorHandler

	// ルーティング設定
	router.SetupRoutes(e, todoHandler, cfg.Server.CORSOrigins)

	// サーバー起動（グレースフルシャットダウン対応）
	go func() {
		addr := fmt.Sprintf(":%s", cfg.Server.Port)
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
