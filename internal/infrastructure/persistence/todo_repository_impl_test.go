package persistence

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
	"github.com/isurugikeito/todo-app-backend/internal/domain/repository"
	"github.com/isurugikeito/todo-app-backend/internal/infrastructure/database/model"
)

// setupTestDB はテスト用のデータベース接続をセットアップ
func setupTestDB(t *testing.T) *gorm.DB {
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=todo_app sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Skipf("skipping integration test: %v", err)
	}

	return db
}

// cleanupTestData はテストデータをクリーンアップ
func cleanupTestData(t *testing.T, db *gorm.DB) {
	if err := db.Exec("DELETE FROM todos").Error; err != nil {
		t.Fatalf("failed to cleanup test data: %v", err)
	}
}

func TestTodoRepositoryImpl_Create(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestData(t, db)

	repo := NewTodoRepository(db)
	ctx := context.Background()

	description := "Test description"
	dueDate := time.Now().UTC().Add(24 * time.Hour)

	todo := &entity.Todo{
		Title:       "Test Todo",
		Description: &description,
		Status:      entity.TodoStatusTodo,
		Priority:    entity.TodoPriorityMedium,
		DueDate:     &dueDate,
	}

	err := repo.Create(ctx, todo)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if todo.ID == uuid.Nil {
		t.Error("expected ID to be set")
	}
	if todo.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
	if todo.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be set")
	}
}

func TestTodoRepositoryImpl_FindByID(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestData(t, db)

	repo := NewTodoRepository(db)
	ctx := context.Background()

	// テストデータ作成
	description := "Find by ID test"
	todo := &entity.Todo{
		Title:       "Test Todo",
		Description: &description,
		Status:      entity.TodoStatusTodo,
		Priority:    entity.TodoPriorityLow,
	}
	if err := repo.Create(ctx, todo); err != nil {
		t.Fatalf("failed to create test data: %v", err)
	}

	// 検索テスト
	found, err := repo.FindByID(ctx, todo.ID)
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}

	if found.ID != todo.ID {
		t.Errorf("expected ID %v, got %v", todo.ID, found.ID)
	}
	if found.Title != todo.Title {
		t.Errorf("expected Title %s, got %s", todo.Title, found.Title)
	}

	// 存在しないIDでの検索
	_, err = repo.FindByID(ctx, uuid.New())
	if err != entity.ErrTodoNotFound {
		t.Errorf("expected ErrTodoNotFound, got %v", err)
	}
}

func TestTodoRepositoryImpl_FindAll(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestData(t, db)

	repo := NewTodoRepository(db)
	ctx := context.Background()

	// テストデータ作成
	todos := []*entity.Todo{
		{
			Title:    "Todo 1",
			Status:   entity.TodoStatusTodo,
			Priority: entity.TodoPriorityHigh,
		},
		{
			Title:    "Todo 2",
			Status:   entity.TodoStatusInProgress,
			Priority: entity.TodoPriorityMedium,
		},
		{
			Title:    "Todo 3",
			Status:   entity.TodoStatusDone,
			Priority: entity.TodoPriorityLow,
		},
	}

	for _, todo := range todos {
		if err := repo.Create(ctx, todo); err != nil {
			t.Fatalf("failed to create test data: %v", err)
		}
	}

	tests := []struct {
		name        string
		filter      *repository.TodoFilter
		wantCount   int
		wantTotal   int64
		description string
	}{
		{
			name: "no filter",
			filter: &repository.TodoFilter{
				SortBy:    repository.DefaultSortBy,
				SortOrder: repository.DefaultSortOrder,
				Limit:     repository.DefaultPageSize,
				Offset:    0,
			},
			wantCount:   3,
			wantTotal:   3,
			description: "should return all todos",
		},
		{
			name: "filter by status",
			filter: &repository.TodoFilter{
				Status:    ptrToStatus(entity.TodoStatusTodo),
				SortBy:    repository.DefaultSortBy,
				SortOrder: repository.DefaultSortOrder,
				Limit:     repository.DefaultPageSize,
				Offset:    0,
			},
			wantCount:   1,
			wantTotal:   1,
			description: "should return only TODO status",
		},
		{
			name: "filter by priority",
			filter: &repository.TodoFilter{
				Priority:  ptrToPriority(entity.TodoPriorityHigh),
				SortBy:    repository.DefaultSortBy,
				SortOrder: repository.DefaultSortOrder,
				Limit:     repository.DefaultPageSize,
				Offset:    0,
			},
			wantCount:   1,
			wantTotal:   1,
			description: "should return only HIGH priority",
		},
		{
			name: "with pagination",
			filter: &repository.TodoFilter{
				SortBy:    repository.DefaultSortBy,
				SortOrder: repository.DefaultSortOrder,
				Limit:     2,
				Offset:    0,
			},
			wantCount:   2,
			wantTotal:   3,
			description: "should return first 2 todos",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, total, err := repo.FindAll(ctx, tt.filter)
			if err != nil {
				t.Fatalf("FindAll failed: %v", err)
			}

			if len(results) != tt.wantCount {
				t.Errorf("expected %d todos, got %d", tt.wantCount, len(results))
			}
			if total != tt.wantTotal {
				t.Errorf("expected total %d, got %d", tt.wantTotal, total)
			}
		})
	}
}

func TestTodoRepositoryImpl_Update(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestData(t, db)

	repo := NewTodoRepository(db)
	ctx := context.Background()

	// テストデータ作成
	todo := &entity.Todo{
		Title:    "Original Title",
		Status:   entity.TodoStatusTodo,
		Priority: entity.TodoPriorityLow,
	}
	if err := repo.Create(ctx, todo); err != nil {
		t.Fatalf("failed to create test data: %v", err)
	}

	// 更新
	newDescription := "Updated description"
	todo.Title = "Updated Title"
	todo.Description = &newDescription
	todo.Status = entity.TodoStatusInProgress
	todo.Priority = entity.TodoPriorityHigh

	err := repo.Update(ctx, todo)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// 更新確認
	updated, err := repo.FindByID(ctx, todo.ID)
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}

	if updated.Title != "Updated Title" {
		t.Errorf("expected Title 'Updated Title', got %s", updated.Title)
	}
	if updated.Status != entity.TodoStatusInProgress {
		t.Errorf("expected Status IN_PROGRESS, got %s", updated.Status)
	}
	if updated.Priority != entity.TodoPriorityHigh {
		t.Errorf("expected Priority HIGH, got %s", updated.Priority)
	}
}

func TestTodoRepositoryImpl_Delete(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestData(t, db)

	repo := NewTodoRepository(db)
	ctx := context.Background()

	// テストデータ作成
	todo := &entity.Todo{
		Title:    "To be deleted",
		Status:   entity.TodoStatusTodo,
		Priority: entity.TodoPriorityMedium,
	}
	if err := repo.Create(ctx, todo); err != nil {
		t.Fatalf("failed to create test data: %v", err)
	}

	// 削除
	err := repo.Delete(ctx, todo.ID)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// 削除確認（論理削除なので通常の検索では見つからない）
	_, err = repo.FindByID(ctx, todo.ID)
	if err != entity.ErrTodoNotFound {
		t.Errorf("expected ErrTodoNotFound after soft delete, got %v", err)
	}

	// データベースには残っている確認
	var count int64
	db.Unscoped().Model(&model.Todo{}).Where("id = ?", todo.ID).Count(&count)
	if count != 1 {
		t.Errorf("expected record to exist in database after soft delete")
	}
}

func TestTodoRepositoryImpl_HardDelete(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestData(t, db)

	repo := NewTodoRepository(db)
	ctx := context.Background()

	// テストデータ作成
	todo := &entity.Todo{
		Title:    "To be hard deleted",
		Status:   entity.TodoStatusTodo,
		Priority: entity.TodoPriorityMedium,
	}
	if err := repo.Create(ctx, todo); err != nil {
		t.Fatalf("failed to create test data: %v", err)
	}

	// 物理削除
	err := repo.HardDelete(ctx, todo.ID)
	if err != nil {
		t.Fatalf("HardDelete failed: %v", err)
	}

	// データベースから完全に削除されている確認
	var count int64
	db.Unscoped().Model(&model.Todo{}).Where("id = ?", todo.ID).Count(&count)
	if count != 0 {
		t.Errorf("expected record to be removed from database after hard delete")
	}
}

func TestTodoRepositoryImpl_CountByStatus(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestData(t, db)

	repo := NewTodoRepository(db)
	ctx := context.Background()

	// テストデータ作成
	todos := []*entity.Todo{
		{Title: "Todo 1", Status: entity.TodoStatusTodo, Priority: entity.TodoPriorityLow},
		{Title: "Todo 2", Status: entity.TodoStatusTodo, Priority: entity.TodoPriorityLow},
		{Title: "Todo 3", Status: entity.TodoStatusInProgress, Priority: entity.TodoPriorityLow},
		{Title: "Todo 4", Status: entity.TodoStatusDone, Priority: entity.TodoPriorityLow},
	}

	for _, todo := range todos {
		if err := repo.Create(ctx, todo); err != nil {
			t.Fatalf("failed to create test data: %v", err)
		}
	}

	counts, err := repo.CountByStatus(ctx)
	if err != nil {
		t.Fatalf("CountByStatus failed: %v", err)
	}

	if counts[entity.TodoStatusTodo] != 2 {
		t.Errorf("expected TODO count 2, got %d", counts[entity.TodoStatusTodo])
	}
	if counts[entity.TodoStatusInProgress] != 1 {
		t.Errorf("expected IN_PROGRESS count 1, got %d", counts[entity.TodoStatusInProgress])
	}
	if counts[entity.TodoStatusDone] != 1 {
		t.Errorf("expected DONE count 1, got %d", counts[entity.TodoStatusDone])
	}
}

func TestTodoRepositoryImpl_CountByPriority(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestData(t, db)

	repo := NewTodoRepository(db)
	ctx := context.Background()

	// テストデータ作成
	todos := []*entity.Todo{
		{Title: "Todo 1", Status: entity.TodoStatusTodo, Priority: entity.TodoPriorityLow},
		{Title: "Todo 2", Status: entity.TodoStatusTodo, Priority: entity.TodoPriorityMedium},
		{Title: "Todo 3", Status: entity.TodoStatusTodo, Priority: entity.TodoPriorityMedium},
		{Title: "Todo 4", Status: entity.TodoStatusTodo, Priority: entity.TodoPriorityHigh},
	}

	for _, todo := range todos {
		if err := repo.Create(ctx, todo); err != nil {
			t.Fatalf("failed to create test data: %v", err)
		}
	}

	counts, err := repo.CountByPriority(ctx)
	if err != nil {
		t.Fatalf("CountByPriority failed: %v", err)
	}

	if counts[entity.TodoPriorityLow] != 1 {
		t.Errorf("expected LOW count 1, got %d", counts[entity.TodoPriorityLow])
	}
	if counts[entity.TodoPriorityMedium] != 2 {
		t.Errorf("expected MEDIUM count 2, got %d", counts[entity.TodoPriorityMedium])
	}
	if counts[entity.TodoPriorityHigh] != 1 {
		t.Errorf("expected HIGH count 1, got %d", counts[entity.TodoPriorityHigh])
	}
}

func TestTodoRepositoryImpl_FindOverdue(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestData(t, db)

	repo := NewTodoRepository(db)
	ctx := context.Background()

	now := time.Now().UTC()
	pastDate := now.Add(-24 * time.Hour)
	futureDate := now.Add(24 * time.Hour)

	// テストデータ作成
	todos := []*entity.Todo{
		{
			Title:    "Overdue 1",
			Status:   entity.TodoStatusTodo,
			Priority: entity.TodoPriorityHigh,
			DueDate:  &pastDate,
		},
		{
			Title:    "Overdue 2",
			Status:   entity.TodoStatusInProgress,
			Priority: entity.TodoPriorityMedium,
			DueDate:  &pastDate,
		},
		{
			Title:    "Not Overdue",
			Status:   entity.TodoStatusTodo,
			Priority: entity.TodoPriorityLow,
			DueDate:  &futureDate,
		},
		{
			Title:    "Done but Overdue",
			Status:   entity.TodoStatusDone,
			Priority: entity.TodoPriorityMedium,
			DueDate:  &pastDate,
		},
	}

	for _, todo := range todos {
		if err := repo.Create(ctx, todo); err != nil {
			t.Fatalf("failed to create test data: %v", err)
		}
	}

	overdue, err := repo.FindOverdue(ctx, 10)
	if err != nil {
		t.Fatalf("FindOverdue failed: %v", err)
	}

	// 期限切れで未完了のタスクは2件
	if len(overdue) != 2 {
		t.Errorf("expected 2 overdue todos, got %d", len(overdue))
	}

	// 完了済みは含まれない
	for _, todo := range overdue {
		if todo.Status == entity.TodoStatusDone {
			t.Error("overdue should not include DONE status")
		}
	}
}

// Helper functions

func ptrToStatus(s entity.TodoStatus) *entity.TodoStatus {
	return &s
}

func ptrToPriority(p entity.TodoPriority) *entity.TodoPriority {
	return &p
}
