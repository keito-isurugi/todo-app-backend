package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/isurugikeito/todo-app-backend/api/proto"
	"github.com/isurugikeito/todo-app-backend/pkg/errors"
	"github.com/isurugikeito/todo-app-backend/internal/domain/repository"
	"github.com/isurugikeito/todo-app-backend/internal/usecase"
	"github.com/isurugikeito/todo-app-backend/pkg/logger"
	"go.uber.org/zap"
)

// TodoService はgRPC TodoServiceの実装
type TodoService struct {
	pb.UnimplementedTodoServiceServer
	todoUsecase usecase.TodoUsecase
}

// NewTodoService は新しいTodoServiceを作成
func NewTodoService(todoUsecase usecase.TodoUsecase) *TodoService {
	return &TodoService{
		todoUsecase: todoUsecase,
	}
}

// CreateTodo は新しいTODOを作成
func (s *TodoService) CreateTodo(ctx context.Context, req *pb.CreateTodoRequest) (*pb.TodoResponse, error) {
	// リクエストをDTOに変換
	dtoInput := toDTOCreateTodoInput(req)

	// ユースケース実行
	output, err := s.todoUsecase.CreateTodo(ctx, dtoInput)
	if err != nil {
		logger.Error("Failed to create todo", zap.Error(err))
		appErr := errors.ConvertDomainError(err)
		return nil, convertToGRPCError(appErr)
	}

	// レスポンスに変換
	return toGRPCTodoResponse(output), nil
}

// GetTodo はIDでTODOを取得
func (s *TodoService) GetTodo(ctx context.Context, req *pb.GetTodoRequest) (*pb.TodoResponse, error) {
	// UUID変換
	id, err := parseUUID(req.Id)
	if err != nil {
		logger.Warn("Invalid TODO ID format", zap.String("id", req.Id))
		return nil, status.Error(codes.InvalidArgument, "Invalid TODO ID format")
	}

	// ユースケース実行
	output, err := s.todoUsecase.GetTodo(ctx, id)
	if err != nil {
		logger.Error("Failed to get todo", zap.String("id", req.Id), zap.Error(err))
		appErr := errors.ConvertDomainError(err)
		return nil, convertToGRPCError(appErr)
	}

	// レスポンスに変換
	return toGRPCTodoResponse(output), nil
}

// ListTodos はTODO一覧を取得
func (s *TodoService) ListTodos(ctx context.Context, req *pb.ListTodosRequest) (*pb.ListTodosResponse, error) {
	// リクエストをDTOに変換
	query := toDTOListTodosQuery(req)

	// ユースケース実行
	output, err := s.todoUsecase.ListTodos(ctx, query)
	if err != nil {
		logger.Error("Failed to list todos", zap.Error(err))
		appErr := errors.ConvertDomainError(err)
		return nil, convertToGRPCError(appErr)
	}

	// レスポンスに変換
	return toGRPCListTodosResponse(output), nil
}

// UpdateTodo はTODOを更新
func (s *TodoService) UpdateTodo(ctx context.Context, req *pb.UpdateTodoRequest) (*pb.TodoResponse, error) {
	// UUID変換
	id, err := parseUUID(req.Id)
	if err != nil {
		logger.Warn("Invalid TODO ID format", zap.String("id", req.Id))
		return nil, status.Error(codes.InvalidArgument, "Invalid TODO ID format")
	}

	// リクエストをDTOに変換
	dtoInput := toDTOUpdateTodoInput(req)

	// ユースケース実行
	output, err := s.todoUsecase.UpdateTodo(ctx, id, dtoInput)
	if err != nil {
		logger.Error("Failed to update todo", zap.String("id", req.Id), zap.Error(err))
		appErr := errors.ConvertDomainError(err)
		return nil, convertToGRPCError(appErr)
	}

	// レスポンスに変換
	return toGRPCTodoResponse(output), nil
}

// DeleteTodo はTODOを削除
func (s *TodoService) DeleteTodo(ctx context.Context, req *pb.DeleteTodoRequest) (*pb.DeleteResponse, error) {
	// UUID変換
	id, err := parseUUID(req.Id)
	if err != nil {
		logger.Warn("Invalid TODO ID format", zap.String("id", req.Id))
		return nil, status.Error(codes.InvalidArgument, "Invalid TODO ID format")
	}

	// ユースケース実行
	err = s.todoUsecase.DeleteTodo(ctx, id)
	if err != nil {
		logger.Error("Failed to delete todo", zap.String("id", req.Id), zap.Error(err))
		appErr := errors.ConvertDomainError(err)
		return nil, convertToGRPCError(appErr)
	}

	return &pb.DeleteResponse{
		Success: true,
		Message: "TODO deleted successfully",
	}, nil
}

// GetStats はTODO統計情報を取得
func (s *TodoService) GetStats(ctx context.Context, req *pb.GetStatsRequest) (*pb.StatsResponse, error) {
	// ユースケース実行
	output, err := s.todoUsecase.GetTodoStats(ctx)
	if err != nil {
		logger.Error("Failed to get todo stats", zap.Error(err))
		appErr := errors.ConvertDomainError(err)
		return nil, convertToGRPCError(appErr)
	}

	// レスポンスに変換
	return toGRPCStatsResponse(output), nil
}

// GetOverdueTodos は期限切れのTODOを取得
func (s *TodoService) GetOverdueTodos(ctx context.Context, req *pb.GetOverdueTodosRequest) (*pb.ListTodosResponse, error) {
	// 制限値の設定
	limit := repository.DefaultPageSize
	if req.Limit > 0 {
		limit = int(req.Limit)
		if limit > repository.MaxPageSize {
			limit = repository.MaxPageSize
		}
	}

	// ユースケース実行
	outputs, err := s.todoUsecase.GetOverdueTodos(ctx, limit)
	if err != nil {
		logger.Error("Failed to get overdue todos", zap.Error(err))
		appErr := errors.ConvertDomainError(err)
		return nil, convertToGRPCError(appErr)
	}

	// レスポンスに変換
	return toGRPCOverdueTodosResponse(outputs), nil
}

