package mapper

import (
	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
	"github.com/isurugikeito/todo-app-backend/internal/infrastructure/database/model"
)

// ToModel はドメインエンティティをGORMモデルに変換
func ToModel(todo *entity.Todo) *model.Todo {
	return &model.Todo{
		ID:          todo.ID,
		Title:       todo.Title,
		Description: todo.Description,
		Status:      string(todo.Status),
		Priority:    string(todo.Priority),
		DueDate:     todo.DueDate,
		CreatedAt:   todo.CreatedAt,
		UpdatedAt:   todo.UpdatedAt,
		DeletedAt:   todo.DeletedAt,
	}
}

// ToEntity はGORMモデルをドメインエンティティに変換
func ToEntity(model *model.Todo) *entity.Todo {
	return &entity.Todo{
		ID:          model.ID,
		Title:       model.Title,
		Description: model.Description,
		Status:      entity.TodoStatus(model.Status),
		Priority:    entity.TodoPriority(model.Priority),
		DueDate:     model.DueDate,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
		DeletedAt:   model.DeletedAt,
	}
}

// ToEntities は複数のGORMモデルをドメインエンティティのスライスに変換
func ToEntities(models []*model.Todo) []*entity.Todo {
	entities := make([]*entity.Todo, len(models))
	for i, m := range models {
		entities[i] = ToEntity(m)
	}
	return entities
}
