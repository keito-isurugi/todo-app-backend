package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
	"github.com/isurugikeito/todo-app-backend/internal/domain/repository"
	"github.com/isurugikeito/todo-app-backend/internal/usecase/dto"
)

// MockTodoRepository はTodoRepositoryのモック
type MockTodoRepository struct {
	mock.Mock
}

func (m *MockTodoRepository) Create(ctx context.Context, todo *entity.Todo) error {
	args := m.Called(ctx, todo)
	// モック時にIDを設定
	if args.Error(0) == nil {
		todo.ID = uuid.New()
		todo.CreatedAt = time.Now().UTC()
		todo.UpdatedAt = time.Now().UTC()
	}
	return args.Error(0)
}

func (m *MockTodoRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Todo, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Todo), args.Error(1)
}

func (m *MockTodoRepository) FindAll(ctx context.Context, filter *repository.TodoFilter) ([]*entity.Todo, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*entity.Todo), int64(args.Int(1)), args.Error(2)
}

func (m *MockTodoRepository) Update(ctx context.Context, todo *entity.Todo) error {
	args := m.Called(ctx, todo)
	if args.Error(0) == nil {
		todo.UpdatedAt = time.Now().UTC()
	}
	return args.Error(0)
}

func (m *MockTodoRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTodoRepository) HardDelete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTodoRepository) CountByStatus(ctx context.Context) (map[entity.TodoStatus]int64, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[entity.TodoStatus]int64), args.Error(1)
}

func (m *MockTodoRepository) CountByPriority(ctx context.Context) (map[entity.TodoPriority]int64, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[entity.TodoPriority]int64), args.Error(1)
}

func (m *MockTodoRepository) FindOverdue(ctx context.Context, limit int) ([]*entity.Todo, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Todo), args.Error(1)
}

// テストヘルパー関数

func ptrString(s string) *string {
	return &s
}

func ptrStatus(s entity.TodoStatus) *entity.TodoStatus {
	return &s
}

func ptrPriority(p entity.TodoPriority) *entity.TodoPriority {
	return &p
}

func ptrTime(t time.Time) *time.Time {
	return &t
}

// テストケース

func TestTodoUsecaseImpl_CreateTodo(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		input := &dto.CreateTodoInput{
			Title:       "Test Todo",
			Description: ptrString("Test Description"),
			Status:      ptrStatus(entity.TodoStatusTodo),
			Priority:    ptrPriority(entity.TodoPriorityHigh),
		}

		mockRepo.On("Create", ctx, mock.AnythingOfType("*entity.Todo")).Return(nil)

		output, err := usecase.CreateTodo(ctx, input)

		assert.NoError(t, err)
		assert.NotNil(t, output)
		assert.Equal(t, "Test Todo", output.Title)
		assert.Equal(t, entity.TodoStatusTodo, output.Status)
		assert.Equal(t, entity.TodoPriorityHigh, output.Priority)
		mockRepo.AssertExpectations(t)
	})

	t.Run("validation error - empty title", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		input := &dto.CreateTodoInput{
			Title: "",
		}

		output, err := usecase.CreateTodo(ctx, input)

		assert.Error(t, err)
		assert.Nil(t, output)
		assert.Contains(t, err.Error(), "validation failed")
	})

	t.Run("repository error", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		input := &dto.CreateTodoInput{
			Title: "Test Todo",
		}

		repoErr := errors.New("database error")
		mockRepo.On("Create", ctx, mock.AnythingOfType("*entity.Todo")).Return(repoErr)

		output, err := usecase.CreateTodo(ctx, input)

		assert.Error(t, err)
		assert.Nil(t, output)
		assert.Contains(t, err.Error(), "failed to create todo")
		mockRepo.AssertExpectations(t)
	})
}

func TestTodoUsecaseImpl_GetTodo(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		id := uuid.New()
		expectedTodo := &entity.Todo{
			ID:       id,
			Title:    "Test Todo",
			Status:   entity.TodoStatusTodo,
			Priority: entity.TodoPriorityMedium,
		}

		mockRepo.On("FindByID", ctx, id).Return(expectedTodo, nil)

		output, err := usecase.GetTodo(ctx, id)

		assert.NoError(t, err)
		assert.NotNil(t, output)
		assert.Equal(t, id, output.ID)
		assert.Equal(t, "Test Todo", output.Title)
		mockRepo.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		id := uuid.New()
		mockRepo.On("FindByID", ctx, id).Return(nil, entity.ErrTodoNotFound)

		output, err := usecase.GetTodo(ctx, id)

		assert.Error(t, err)
		assert.Nil(t, output)
		assert.Contains(t, err.Error(), "failed to get todo")
		mockRepo.AssertExpectations(t)
	})
}

func TestTodoUsecaseImpl_ListTodos(t *testing.T) {
	ctx := context.Background()

	t.Run("success with default query", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		todos := []*entity.Todo{
			{ID: uuid.New(), Title: "Todo 1", Status: entity.TodoStatusTodo, Priority: entity.TodoPriorityLow},
			{ID: uuid.New(), Title: "Todo 2", Status: entity.TodoStatusInProgress, Priority: entity.TodoPriorityMedium},
		}

		mockRepo.On("FindAll", ctx, mock.AnythingOfType("*repository.TodoFilter")).Return(todos, 2, nil)

		query := &dto.ListTodosQuery{}
		output, err := usecase.ListTodos(ctx, query)

		assert.NoError(t, err)
		assert.NotNil(t, output)
		assert.Equal(t, 2, len(output.Items))
		assert.Equal(t, int64(2), output.Total)
		assert.Equal(t, 1, output.Page)
		assert.Equal(t, 1, output.TotalPages)
		mockRepo.AssertExpectations(t)
	})

	t.Run("success with filters", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		todos := []*entity.Todo{
			{ID: uuid.New(), Title: "Todo 1", Status: entity.TodoStatusTodo, Priority: entity.TodoPriorityHigh},
		}

		mockRepo.On("FindAll", ctx, mock.AnythingOfType("*repository.TodoFilter")).Return(todos, 1, nil)

		query := &dto.ListTodosQuery{
			Status:    ptrStatus(entity.TodoStatusTodo),
			Priority:  ptrPriority(entity.TodoPriorityHigh),
			Page:      1,
			PageSize:  10,
			SortBy:    "createdAt",
			SortOrder: "desc",
		}
		output, err := usecase.ListTodos(ctx, query)

		assert.NoError(t, err)
		assert.NotNil(t, output)
		assert.Equal(t, 1, len(output.Items))
		assert.Equal(t, int64(1), output.Total)
		mockRepo.AssertExpectations(t)
	})

	t.Run("success with pagination", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		todos := []*entity.Todo{
			{ID: uuid.New(), Title: "Todo 1", Status: entity.TodoStatusTodo, Priority: entity.TodoPriorityLow},
		}

		mockRepo.On("FindAll", ctx, mock.AnythingOfType("*repository.TodoFilter")).Return(todos, 25, nil)

		query := &dto.ListTodosQuery{
			Page:     2,
			PageSize: 10,
		}
		output, err := usecase.ListTodos(ctx, query)

		assert.NoError(t, err)
		assert.NotNil(t, output)
		assert.Equal(t, 2, output.Page)
		assert.Equal(t, 10, output.PageSize)
		assert.Equal(t, int64(25), output.Total)
		assert.Equal(t, 3, output.TotalPages)
		mockRepo.AssertExpectations(t)
	})
}

func TestTodoUsecaseImpl_UpdateTodo(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		id := uuid.New()
		existingTodo := &entity.Todo{
			ID:       id,
			Title:    "Old Title",
			Status:   entity.TodoStatusTodo,
			Priority: entity.TodoPriorityLow,
		}

		input := &dto.UpdateTodoInput{
			Title:    ptrString("New Title"),
			Status:   ptrStatus(entity.TodoStatusInProgress),
			Priority: ptrPriority(entity.TodoPriorityHigh),
		}

		mockRepo.On("FindByID", ctx, id).Return(existingTodo, nil)
		mockRepo.On("Update", ctx, mock.AnythingOfType("*entity.Todo")).Return(nil)

		output, err := usecase.UpdateTodo(ctx, id, input)

		assert.NoError(t, err)
		assert.NotNil(t, output)
		assert.Equal(t, "New Title", output.Title)
		assert.Equal(t, entity.TodoStatusInProgress, output.Status)
		assert.Equal(t, entity.TodoPriorityHigh, output.Priority)
		mockRepo.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		id := uuid.New()
		input := &dto.UpdateTodoInput{
			Title: ptrString("New Title"),
		}

		mockRepo.On("FindByID", ctx, id).Return(nil, entity.ErrTodoNotFound)

		output, err := usecase.UpdateTodo(ctx, id, input)

		assert.Error(t, err)
		assert.Nil(t, output)
		mockRepo.AssertExpectations(t)
	})

	t.Run("validation error after update", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		id := uuid.New()
		existingTodo := &entity.Todo{
			ID:       id,
			Title:    "Valid Title",
			Status:   entity.TodoStatusTodo,
			Priority: entity.TodoPriorityLow,
		}

		input := &dto.UpdateTodoInput{
			Title: ptrString(""), // 空のタイトルに更新しようとする
		}

		mockRepo.On("FindByID", ctx, id).Return(existingTodo, nil)

		output, err := usecase.UpdateTodo(ctx, id, input)

		assert.Error(t, err)
		assert.Nil(t, output)
		assert.Contains(t, err.Error(), "validation failed")
		mockRepo.AssertExpectations(t)
	})
}

func TestTodoUsecaseImpl_DeleteTodo(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		id := uuid.New()
		existingTodo := &entity.Todo{
			ID:       id,
			Title:    "Todo to delete",
			Status:   entity.TodoStatusTodo,
			Priority: entity.TodoPriorityLow,
		}

		mockRepo.On("FindByID", ctx, id).Return(existingTodo, nil)
		mockRepo.On("Delete", ctx, id).Return(nil)

		err := usecase.DeleteTodo(ctx, id)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		id := uuid.New()
		mockRepo.On("FindByID", ctx, id).Return(nil, entity.ErrTodoNotFound)

		err := usecase.DeleteTodo(ctx, id)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get todo")
		mockRepo.AssertExpectations(t)
	})
}

func TestTodoUsecaseImpl_GetTodoStats(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		countByStatus := map[entity.TodoStatus]int64{
			entity.TodoStatusTodo:       10,
			entity.TodoStatusInProgress: 5,
			entity.TodoStatusDone:       15,
		}

		countByPriority := map[entity.TodoPriority]int64{
			entity.TodoPriorityLow:    8,
			entity.TodoPriorityMedium: 12,
			entity.TodoPriorityHigh:   10,
		}

		overdueTodos := []*entity.Todo{
			{ID: uuid.New(), Title: "Overdue 1"},
			{ID: uuid.New(), Title: "Overdue 2"},
		}

		mockRepo.On("CountByStatus", ctx).Return(countByStatus, nil)
		mockRepo.On("CountByPriority", ctx).Return(countByPriority, nil)
		mockRepo.On("FindOverdue", ctx, 1000).Return(overdueTodos, nil)

		output, err := usecase.GetTodoStats(ctx)

		assert.NoError(t, err)
		assert.NotNil(t, output)
		assert.Equal(t, int64(30), output.TotalCount) // 10 + 5 + 15
		assert.Equal(t, int64(2), output.OverdueCount)
		assert.Equal(t, countByStatus, output.CountByStatus)
		assert.Equal(t, countByPriority, output.CountByPriority)
		mockRepo.AssertExpectations(t)
	})
}

func TestTodoUsecaseImpl_GetOverdueTodos(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		overdueTodos := []*entity.Todo{
			{ID: uuid.New(), Title: "Overdue 1", Status: entity.TodoStatusTodo, Priority: entity.TodoPriorityHigh},
			{ID: uuid.New(), Title: "Overdue 2", Status: entity.TodoStatusInProgress, Priority: entity.TodoPriorityMedium},
		}

		mockRepo.On("FindOverdue", ctx, 10).Return(overdueTodos, nil)

		output, err := usecase.GetOverdueTodos(ctx, 10)

		assert.NoError(t, err)
		assert.NotNil(t, output)
		assert.Equal(t, 2, len(output))
		mockRepo.AssertExpectations(t)
	})

	t.Run("with default limit", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		overdueTodos := []*entity.Todo{}
		mockRepo.On("FindOverdue", ctx, repository.DefaultPageSize).Return(overdueTodos, nil)

		output, err := usecase.GetOverdueTodos(ctx, 0) // 0は無効なので、デフォルト値が使われる

		assert.NoError(t, err)
		assert.NotNil(t, output)
		mockRepo.AssertExpectations(t)
	})

	t.Run("with max limit exceeded", func(t *testing.T) {
		mockRepo := new(MockTodoRepository)
		usecase := NewTodoUsecase(mockRepo)

		overdueTodos := []*entity.Todo{}
		mockRepo.On("FindOverdue", ctx, repository.MaxPageSize).Return(overdueTodos, nil)

		output, err := usecase.GetOverdueTodos(ctx, 200) // 最大値を超える

		assert.NoError(t, err)
		assert.NotNil(t, output)
		mockRepo.AssertExpectations(t)
	})
}
