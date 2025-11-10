package usecase

import (
	"context"
	"fmt"
	"math"

	"github.com/google/uuid"

	"github.com/isurugikeito/todo-app-backend/internal/domain/repository"
	"github.com/isurugikeito/todo-app-backend/internal/usecase/dto"
)

// todoUsecaseImpl はTodoUsecaseの実装
type todoUsecaseImpl struct {
	todoRepo repository.TodoRepository
}

// NewTodoUsecase は新しいTodoUsecaseを作成
func NewTodoUsecase(todoRepo repository.TodoRepository) TodoUsecase {
	return &todoUsecaseImpl{
		todoRepo: todoRepo,
	}
}

// CreateTodo は新しいTODOを作成
func (u *todoUsecaseImpl) CreateTodo(ctx context.Context, input *dto.CreateTodoInput) (*dto.TodoOutput, error) {
	// DTOからドメインエンティティに変換
	todo := input.ToEntity()

	// バリデーション
	if err := todo.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// 作成
	if err := u.todoRepo.Create(ctx, todo); err != nil {
		return nil, fmt.Errorf("failed to create todo: %w", err)
	}

	// レスポンスDTOに変換して返す
	return dto.FromEntity(todo), nil
}

// GetTodo はIDでTODOを取得
func (u *todoUsecaseImpl) GetTodo(ctx context.Context, id uuid.UUID) (*dto.TodoOutput, error) {
	todo, err := u.todoRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}

	return dto.FromEntity(todo), nil
}

// ListTodos はTODO一覧を取得
func (u *todoUsecaseImpl) ListTodos(ctx context.Context, query *dto.ListTodosQuery) (*dto.TodoListOutput, error) {
	// クエリパラメータをフィルターに変換
	filter := u.queryToFilter(query)

	// バリデーションとデフォルト値設定
	filter.SetDefaults()
	if err := filter.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// データ取得
	todos, total, err := u.todoRepo.FindAll(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list todos: %w", err)
	}

	// ページ情報計算
	page := (filter.Offset / filter.Limit) + 1
	totalPages := int(math.Ceil(float64(total) / float64(filter.Limit)))

	return &dto.TodoListOutput{
		Items:      dto.FromEntities(todos),
		Total:      total,
		Page:       page,
		PageSize:   filter.Limit,
		TotalPages: totalPages,
	}, nil
}

// UpdateTodo はTODOを更新
func (u *todoUsecaseImpl) UpdateTodo(ctx context.Context, id uuid.UUID, input *dto.UpdateTodoInput) (*dto.TodoOutput, error) {
	// 既存のTODOを取得
	todo, err := u.todoRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}

	// 更新内容を適用
	input.ApplyTo(todo)

	// バリデーション
	if err := todo.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// 更新
	if err := u.todoRepo.Update(ctx, todo); err != nil {
		return nil, fmt.Errorf("failed to update todo: %w", err)
	}

	return dto.FromEntity(todo), nil
}

// DeleteTodo はTODOを削除（論理削除）
func (u *todoUsecaseImpl) DeleteTodo(ctx context.Context, id uuid.UUID) error {
	// 存在確認
	_, err := u.todoRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get todo: %w", err)
	}

	// 削除
	if err := u.todoRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}

	return nil
}

// GetTodoStats はTODO統計情報を取得
func (u *todoUsecaseImpl) GetTodoStats(ctx context.Context) (*dto.TodoStatsOutput, error) {
	// ステータス別集計
	countByStatus, err := u.todoRepo.CountByStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to count by status: %w", err)
	}

	// 優先度別集計
	countByPriority, err := u.todoRepo.CountByPriority(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to count by priority: %w", err)
	}

	// 期限切れ集計
	overdueTodos, err := u.todoRepo.FindOverdue(ctx, 1000) // 最大1000件まで
	if err != nil {
		return nil, fmt.Errorf("failed to find overdue todos: %w", err)
	}

	// 総数計算
	var totalCount int64
	for _, count := range countByStatus {
		totalCount += count
	}

	return &dto.TodoStatsOutput{
		TotalCount:      totalCount,
		CountByStatus:   countByStatus,
		CountByPriority: countByPriority,
		OverdueCount:    int64(len(overdueTodos)),
	}, nil
}

// GetOverdueTodos は期限切れのTODOを取得
func (u *todoUsecaseImpl) GetOverdueTodos(ctx context.Context, limit int) ([]*dto.TodoOutput, error) {
	// 制限値のバリデーション
	if limit <= 0 {
		limit = repository.DefaultPageSize
	}
	if limit > repository.MaxPageSize {
		limit = repository.MaxPageSize
	}

	todos, err := u.todoRepo.FindOverdue(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get overdue todos: %w", err)
	}

	return dto.FromEntities(todos), nil
}

// queryToFilter はクエリパラメータをリポジトリフィルターに変換
func (u *todoUsecaseImpl) queryToFilter(query *dto.ListTodosQuery) *repository.TodoFilter {
	filter := &repository.TodoFilter{
		Status:   query.Status,
		Priority: query.Priority,
	}

	// ソート設定
	if query.SortBy != "" {
		filter.SortBy = query.SortBy
	} else {
		filter.SortBy = repository.DefaultSortBy
	}

	if query.SortOrder != "" {
		filter.SortOrder = query.SortOrder
	} else {
		filter.SortOrder = repository.DefaultSortOrder
	}

	// ページネーション設定
	if query.Page > 0 && query.PageSize > 0 {
		filter.Offset = (query.Page - 1) * query.PageSize
		filter.Limit = query.PageSize
	} else {
		filter.Offset = 0
		filter.Limit = repository.DefaultPageSize
	}

	return filter
}
