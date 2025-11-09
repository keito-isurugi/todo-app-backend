package mapper

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
	"github.com/isurugikeito/todo-app-backend/internal/infrastructure/database/model"
)

func TestToModel(t *testing.T) {
	now := time.Now().UTC()
	description := "Test description"
	dueDate := now.Add(24 * time.Hour)

	todo := &entity.Todo{
		ID:          uuid.New(),
		Title:       "Test Todo",
		Description: &description,
		Status:      entity.TodoStatusInProgress,
		Priority:    entity.TodoPriorityHigh,
		DueDate:     &dueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
		DeletedAt:   gorm.DeletedAt{},
	}

	m := ToModel(todo)

	if m.ID != todo.ID {
		t.Errorf("expected ID %v, got %v", todo.ID, m.ID)
	}
	if m.Title != todo.Title {
		t.Errorf("expected Title %s, got %s", todo.Title, m.Title)
	}
	if m.Description == nil || *m.Description != *todo.Description {
		t.Errorf("expected Description %v, got %v", todo.Description, m.Description)
	}
	if m.Status != string(todo.Status) {
		t.Errorf("expected Status %s, got %s", todo.Status, m.Status)
	}
	if m.Priority != string(todo.Priority) {
		t.Errorf("expected Priority %s, got %s", todo.Priority, m.Priority)
	}
}

func TestToEntity(t *testing.T) {
	now := time.Now().UTC()
	description := "Test description"
	dueDate := now.Add(24 * time.Hour)

	m := &model.Todo{
		ID:          uuid.New(),
		Title:       "Test Todo",
		Description: &description,
		Status:      string(entity.TodoStatusInProgress),
		Priority:    string(entity.TodoPriorityHigh),
		DueDate:     &dueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
		DeletedAt:   gorm.DeletedAt{},
	}

	todo := ToEntity(m)

	if todo.ID != m.ID {
		t.Errorf("expected ID %v, got %v", m.ID, todo.ID)
	}
	if todo.Title != m.Title {
		t.Errorf("expected Title %s, got %s", m.Title, todo.Title)
	}
	if todo.Description == nil || *todo.Description != *m.Description {
		t.Errorf("expected Description %v, got %v", m.Description, todo.Description)
	}
	if string(todo.Status) != m.Status {
		t.Errorf("expected Status %s, got %s", m.Status, todo.Status)
	}
	if string(todo.Priority) != m.Priority {
		t.Errorf("expected Priority %s, got %s", m.Priority, todo.Priority)
	}
}

func TestToEntities(t *testing.T) {
	now := time.Now().UTC()
	description1 := "Description 1"
	description2 := "Description 2"

	models := []*model.Todo{
		{
			ID:          uuid.New(),
			Title:       "Todo 1",
			Description: &description1,
			Status:      string(entity.TodoStatusTodo),
			Priority:    string(entity.TodoPriorityLow),
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          uuid.New(),
			Title:       "Todo 2",
			Description: &description2,
			Status:      string(entity.TodoStatusDone),
			Priority:    string(entity.TodoPriorityMedium),
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}

	entities := ToEntities(models)

	if len(entities) != len(models) {
		t.Fatalf("expected %d entities, got %d", len(models), len(entities))
	}

	for i, entity := range entities {
		if entity.ID != models[i].ID {
			t.Errorf("entity[%d]: expected ID %v, got %v", i, models[i].ID, entity.ID)
		}
		if entity.Title != models[i].Title {
			t.Errorf("entity[%d]: expected Title %s, got %s", i, models[i].Title, entity.Title)
		}
	}
}

func TestToEntities_EmptySlice(t *testing.T) {
	models := []*model.Todo{}
	entities := ToEntities(models)

	if len(entities) != 0 {
		t.Errorf("expected empty slice, got %d entities", len(entities))
	}
}
