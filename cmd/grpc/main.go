package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"go.uber.org/zap"

	"github.com/isurugikeito/todo-app-backend/api/proto"
	"github.com/isurugikeito/todo-app-backend/internal/config"
	"github.com/isurugikeito/todo-app-backend/internal/infrastructure/database"
	"github.com/isurugikeito/todo-app-backend/internal/infrastructure/persistence"
	grpcService "github.com/isurugikeito/todo-app-backend/internal/interface/grpc"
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

	logger.Info("Starting TODO App gRPC API Server",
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
	todoService := grpcService.NewTodoService(todoUsecase)

	// gRPCサーバー作成
	s := grpc.NewServer()

	// サービス登録
	proto.RegisterTodoServiceServer(s, todoService)

	// 開発環境ではリフレクションを有効化（grpcurl等で使用可能）
	if cfg.App.Env == "development" {
		reflection.Register(s)
		logger.Info("gRPC reflection enabled for development")
	}

	// リスナー作成
	port := getEnv("GRPC_PORT", "50051")
	addr := fmt.Sprintf(":%s", port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Fatal("Failed to listen", zap.String("address", addr), zap.Error(err))
	}

	logger.Info("Starting gRPC server", zap.String("address", addr))

	// サーバー起動（グレースフルシャットダウン対応）
	go func() {
		if err := s.Serve(lis); err != nil {
			logger.Fatal("Failed to serve gRPC server", zap.Error(err))
		}
	}()

	// シグナル待機
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// グレースフルシャットダウン
	stopped := make(chan struct{})
	go func() {
		s.GracefulStop()
		close(stopped)
	}()

	// タイムアウト設定
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	select {
	case <-stopped:
		logger.Info("Server stopped gracefully")
	case <-ctx.Done():
		logger.Warn("Graceful shutdown timeout, forcing stop")
		s.Stop()
	}

	// データベース接続クローズ
	if err := database.Close(db); err != nil {
		logger.Error("Failed to close database connection", zap.Error(err))
	}

	logger.Info("Server stopped")
}

// getEnv は環境変数を取得（デフォルト値あり）
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

