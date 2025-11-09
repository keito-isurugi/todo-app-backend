package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
)

// フィルタ・ページネーション用の定数
const (
	// DefaultPageSize はデフォルトのページサイズ
	DefaultPageSize = 20

	// MaxPageSize は最大ページサイズ
	MaxPageSize = 100

	// DefaultSortBy はデフォルトのソート項目
	DefaultSortBy = "createdAt"

	// DefaultSortOrder はデフォルトのソート順
	DefaultSortOrder = "desc"
)

// ソート順の定数
const (
	SortOrderAsc  = "asc"
	SortOrderDesc = "desc"
)

// ソート項目の定数
const (
	SortByCreatedAt = "createdAt"
	SortByUpdatedAt = "updatedAt"
	SortByDueDate   = "dueDate"
	SortByPriority  = "priority"
)

// TodoRepository はTODOリポジトリのインターフェース
type TodoRepository interface {
	// Create は新しいTODOを作成する
	Create(ctx context.Context, todo *entity.Todo) error

	// FindByID はIDでTODOを取得する
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Todo, error)

	// FindAll はすべてのTODOを取得する（フィルタリング・ソート・ページネーション対応）
	FindAll(ctx context.Context, filter *TodoFilter) ([]*entity.Todo, int64, error)

	// Update はTODOを更新する
	Update(ctx context.Context, todo *entity.Todo) error

	// Delete はTODOを削除する（論理削除）
	Delete(ctx context.Context, id uuid.UUID) error

	// HardDelete はTODOを物理削除する（開発・テスト用）
	HardDelete(ctx context.Context, id uuid.UUID) error

	// CountByStatus はステータス別のTODO数を取得する
	CountByStatus(ctx context.Context) (map[entity.TodoStatus]int64, error)

	// CountByPriority は優先度別のTODO数を取得する
	CountByPriority(ctx context.Context) (map[entity.TodoPriority]int64, error)

	// FindOverdue は期限切れのTODOを取得する
	FindOverdue(ctx context.Context, limit int) ([]*entity.Todo, error)
}

// TodoFilter はTODO検索のフィルタ条件
type TodoFilter struct {
	// フィルタ条件
	Status   *entity.TodoStatus   `json:"status,omitempty"`
	Priority *entity.TodoPriority `json:"priority,omitempty"`

	// ソート条件
	SortBy    string `json:"sortBy,omitempty"`    // "createdAt", "updatedAt", "dueDate", "priority"
	SortOrder string `json:"sortOrder,omitempty"` // "asc", "desc"

	// ページネーション
	Limit  int `json:"limit,omitempty"`
	Offset int `json:"offset,omitempty"`
}

// NewTodoFilter はデフォルト値を持つTodoFilterを作成する
func NewTodoFilter() *TodoFilter {
	return &TodoFilter{
		SortBy:    DefaultSortBy,
		SortOrder: DefaultSortOrder,
		Limit:     DefaultPageSize,
		Offset:    0,
	}
}

// Validate はフィルタ条件のバリデーションを行う
func (f *TodoFilter) Validate() error {
	// ステータスのバリデーション
	if f.Status != nil && !f.Status.IsValid() {
		return entity.ErrInvalidStatus
	}

	// 優先度のバリデーション
	if f.Priority != nil && !f.Priority.IsValid() {
		return entity.ErrInvalidPriority
	}

	// ソート項目のバリデーション
	validSortBy := map[string]bool{
		SortByCreatedAt: true,
		SortByUpdatedAt: true,
		SortByDueDate:   true,
		SortByPriority:  true,
	}
	if f.SortBy != "" && !validSortBy[f.SortBy] {
		return ErrInvalidSortBy
	}

	// ソート順のバリデーション
	if f.SortOrder != "" && f.SortOrder != SortOrderAsc && f.SortOrder != SortOrderDesc {
		return ErrInvalidSortOrder
	}

	// ページネーションのバリデーション
	if f.Limit < 0 || f.Limit > MaxPageSize {
		return ErrInvalidLimit
	}
	if f.Offset < 0 {
		return ErrInvalidOffset
	}

	return nil
}

// SetDefaults はデフォルト値を設定する
func (f *TodoFilter) SetDefaults() {
	if f.SortBy == "" {
		f.SortBy = DefaultSortBy
	}
	if f.SortOrder == "" {
		f.SortOrder = DefaultSortOrder
	}
	if f.Limit == 0 {
		f.Limit = DefaultPageSize
	}
	if f.Limit > MaxPageSize {
		f.Limit = MaxPageSize
	}
}
