package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/isurugikeito/todo-app-backend/internal/usecase/dto"
)

// TodoUsecase はTODO管理のユースケースインターフェース
type TodoUsecase interface {
	// CreateTodo は新しいTODOを作成
	CreateTodo(ctx context.Context, input *dto.CreateTodoInput) (*dto.TodoOutput, error)

	// GetTodo はIDでTODOを取得
	GetTodo(ctx context.Context, id uuid.UUID) (*dto.TodoOutput, error)

	// ListTodos はTODO一覧を取得
	ListTodos(ctx context.Context, query *dto.ListTodosQuery) (*dto.TodoListOutput, error)

	// UpdateTodo はTODOを更新
	UpdateTodo(ctx context.Context, id uuid.UUID, input *dto.UpdateTodoInput) (*dto.TodoOutput, error)

	// DeleteTodo はTODOを削除（論理削除）
	DeleteTodo(ctx context.Context, id uuid.UUID) error

	// GetTodoStats はTODO統計情報を取得
	GetTodoStats(ctx context.Context) (*dto.TodoStatsOutput, error)

	// GetOverdueTodos は期限切れのTODOを取得
	GetOverdueTodos(ctx context.Context, limit int) ([]*dto.TodoOutput, error)
}
