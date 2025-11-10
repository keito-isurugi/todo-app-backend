package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
)

// CreateTodoInput はTODO作成のリクエストDTO
type CreateTodoInput struct {
	Title       string                `json:"title" validate:"required,min=1,max=100"`
	Description *string               `json:"description" validate:"omitempty,max=1000"`
	Status      *entity.TodoStatus    `json:"status" validate:"omitempty,oneof=TODO IN_PROGRESS DONE"`
	Priority    *entity.TodoPriority  `json:"priority" validate:"omitempty,oneof=LOW MEDIUM HIGH"`
	DueDate     *time.Time            `json:"due_date"`
}

// UpdateTodoInput はTODO更新のリクエストDTO
type UpdateTodoInput struct {
	Title       *string               `json:"title" validate:"omitempty,min=1,max=100"`
	Description *string               `json:"description" validate:"omitempty,max=1000"`
	Status      *entity.TodoStatus    `json:"status" validate:"omitempty,oneof=TODO IN_PROGRESS DONE"`
	Priority    *entity.TodoPriority  `json:"priority" validate:"omitempty,oneof=LOW MEDIUM HIGH"`
	DueDate     *time.Time            `json:"due_date"`
}

// TodoOutput はTODOのレスポンスDTO
type TodoOutput struct {
	ID          uuid.UUID             `json:"id"`
	Title       string                `json:"title"`
	Description *string               `json:"description"`
	Status      entity.TodoStatus     `json:"status"`
	Priority    entity.TodoPriority   `json:"priority"`
	DueDate     *time.Time            `json:"due_date"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
}

// TodoListOutput はTODO一覧のレスポンスDTO
type TodoListOutput struct {
	Items      []*TodoOutput `json:"items"`
	Total      int64         `json:"total"`
	Page       int           `json:"page"`
	PageSize   int           `json:"page_size"`
	TotalPages int           `json:"total_pages"`
}

// ListTodosQuery はTODO一覧取得のクエリパラメータDTO
type ListTodosQuery struct {
	Status    *entity.TodoStatus    `json:"status" validate:"omitempty,oneof=TODO IN_PROGRESS DONE"`
	Priority  *entity.TodoPriority  `json:"priority" validate:"omitempty,oneof=LOW MEDIUM HIGH"`
	SortBy    string                `json:"sort_by" validate:"omitempty,oneof=createdAt updatedAt dueDate priority"`
	SortOrder string                `json:"sort_order" validate:"omitempty,oneof=asc desc"`
	Page      int                   `json:"page" validate:"omitempty,min=1"`
	PageSize  int                   `json:"page_size" validate:"omitempty,min=1,max=100"`
}

// TodoStatsOutput はTODO統計情報のレスポンスDTO
type TodoStatsOutput struct {
	TotalCount       int64                              `json:"total_count"`
	CountByStatus    map[entity.TodoStatus]int64        `json:"count_by_status"`
	CountByPriority  map[entity.TodoPriority]int64      `json:"count_by_priority"`
	OverdueCount     int64                              `json:"overdue_count"`
}

// ToEntity はCreateTodoInputをドメインエンティティに変換
func (i *CreateTodoInput) ToEntity() *entity.Todo {
	todo := &entity.Todo{
		Title:       i.Title,
		Description: i.Description,
		DueDate:     i.DueDate,
	}

	// デフォルト値の設定
	if i.Status != nil {
		todo.Status = *i.Status
	} else {
		todo.Status = entity.TodoStatusTodo
	}

	if i.Priority != nil {
		todo.Priority = *i.Priority
	} else {
		todo.Priority = entity.TodoPriorityMedium
	}

	return todo
}

// ApplyTo はUpdateTodoInputをドメインエンティティに適用
func (i *UpdateTodoInput) ApplyTo(todo *entity.Todo) {
	if i.Title != nil {
		todo.Title = *i.Title
	}
	if i.Description != nil {
		todo.Description = i.Description
	}
	if i.Status != nil {
		todo.Status = *i.Status
	}
	if i.Priority != nil {
		todo.Priority = *i.Priority
	}
	if i.DueDate != nil {
		todo.DueDate = i.DueDate
	}
}

// FromEntity はドメインエンティティをTodoOutputに変換
func FromEntity(todo *entity.Todo) *TodoOutput {
	return &TodoOutput{
		ID:          todo.ID,
		Title:       todo.Title,
		Description: todo.Description,
		Status:      todo.Status,
		Priority:    todo.Priority,
		DueDate:     todo.DueDate,
		CreatedAt:   todo.CreatedAt,
		UpdatedAt:   todo.UpdatedAt,
	}
}

// FromEntities は複数のドメインエンティティをTodoOutputのスライスに変換
func FromEntities(todos []*entity.Todo) []*TodoOutput {
	outputs := make([]*TodoOutput, len(todos))
	for i, todo := range todos {
		outputs[i] = FromEntity(todo)
	}
	return outputs
}
