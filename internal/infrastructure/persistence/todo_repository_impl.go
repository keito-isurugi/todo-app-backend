package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
	"github.com/isurugikeito/todo-app-backend/internal/domain/repository"
	"github.com/isurugikeito/todo-app-backend/internal/infrastructure/database/mapper"
	"github.com/isurugikeito/todo-app-backend/internal/infrastructure/database/model"
)

// todoRepositoryImpl はTodoRepositoryの実装
type todoRepositoryImpl struct {
	db *gorm.DB
}

// NewTodoRepository は新しいTodoRepositoryの実装を作成
func NewTodoRepository(db *gorm.DB) repository.TodoRepository {
	return &todoRepositoryImpl{
		db: db,
	}
}

// Create は新しいTODOを作成
func (r *todoRepositoryImpl) Create(ctx context.Context, todo *entity.Todo) error {
	m := mapper.ToModel(todo)

	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("failed to create todo: %w", err)
	}

	// 作成されたデータをエンティティに反映
	*todo = *mapper.ToEntity(m)
	return nil
}

// FindByID はIDでTODOを検索
func (r *todoRepositoryImpl) FindByID(ctx context.Context, id uuid.UUID) (*entity.Todo, error) {
	var m model.Todo

	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, entity.ErrTodoNotFound
		}
		return nil, fmt.Errorf("failed to find todo: %w", err)
	}

	return mapper.ToEntity(&m), nil
}

// FindAll は条件に一致するTODOを全て取得
func (r *todoRepositoryImpl) FindAll(ctx context.Context, filter *repository.TodoFilter) ([]*entity.Todo, int64, error) {
	var models []*model.Todo
	var total int64

	// クエリの基本設定
	query := r.db.WithContext(ctx).Model(&model.Todo{})

	// フィルター適用
	query = r.applyFilters(query, filter)

	// 総件数を取得
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count todos: %w", err)
	}

	// ソート適用
	query = r.applySorting(query, filter)

	// ページネーション適用
	query = query.Offset(filter.Offset).Limit(filter.Limit)

	// データ取得
	if err := query.Find(&models).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to find todos: %w", err)
	}

	return mapper.ToEntities(models), total, nil
}

// Update はTODOを更新
func (r *todoRepositoryImpl) Update(ctx context.Context, todo *entity.Todo) error {
	m := mapper.ToModel(todo)

	result := r.db.WithContext(ctx).
		Model(&model.Todo{}).
		Where("id = ?", todo.ID).
		Updates(map[string]interface{}{
			"title":       m.Title,
			"description": m.Description,
			"status":      m.Status,
			"priority":    m.Priority,
			"due_date":    m.DueDate,
			"updated_at":  time.Now().UTC(),
		})

	if result.Error != nil {
		return fmt.Errorf("failed to update todo: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return entity.ErrTodoNotFound
	}

	// 更新後のデータを取得
	updated, err := r.FindByID(ctx, todo.ID)
	if err != nil {
		return err
	}

	*todo = *updated
	return nil
}

// Delete はTODOを論理削除
func (r *todoRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&model.Todo{}, "id = ?", id)

	if result.Error != nil {
		return fmt.Errorf("failed to delete todo: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return entity.ErrTodoNotFound
	}

	return nil
}

// HardDelete はTODOを物理削除
func (r *todoRepositoryImpl) HardDelete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Unscoped().Delete(&model.Todo{}, "id = ?", id)

	if result.Error != nil {
		return fmt.Errorf("failed to hard delete todo: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return entity.ErrTodoNotFound
	}

	return nil
}

// CountByStatus はステータス別のTODO件数を取得
func (r *todoRepositoryImpl) CountByStatus(ctx context.Context) (map[entity.TodoStatus]int64, error) {
	var results []struct {
		Status string
		Count  int64
	}

	if err := r.db.WithContext(ctx).
		Model(&model.Todo{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Scan(&results).Error; err != nil {
		return nil, fmt.Errorf("failed to count by status: %w", err)
	}

	counts := make(map[entity.TodoStatus]int64)
	for _, result := range results {
		counts[entity.TodoStatus(result.Status)] = result.Count
	}

	return counts, nil
}

// CountByPriority は優先度別のTODO件数を取得
func (r *todoRepositoryImpl) CountByPriority(ctx context.Context) (map[entity.TodoPriority]int64, error) {
	var results []struct {
		Priority string
		Count    int64
	}

	if err := r.db.WithContext(ctx).
		Model(&model.Todo{}).
		Select("priority, COUNT(*) as count").
		Group("priority").
		Scan(&results).Error; err != nil {
		return nil, fmt.Errorf("failed to count by priority: %w", err)
	}

	counts := make(map[entity.TodoPriority]int64)
	for _, result := range results {
		counts[entity.TodoPriority(result.Priority)] = result.Count
	}

	return counts, nil
}

// FindOverdue は期限切れのTODOを取得
func (r *todoRepositoryImpl) FindOverdue(ctx context.Context, limit int) ([]*entity.Todo, error) {
	var models []*model.Todo
	now := time.Now().UTC()

	if err := r.db.WithContext(ctx).
		Where("due_date < ?", now).
		Where("status != ?", string(entity.TodoStatusDone)).
		Order("due_date ASC").
		Limit(limit).
		Find(&models).Error; err != nil {
		return nil, fmt.Errorf("failed to find overdue todos: %w", err)
	}

	return mapper.ToEntities(models), nil
}

// applyFilters はフィルター条件を適用
func (r *todoRepositoryImpl) applyFilters(query *gorm.DB, filter *repository.TodoFilter) *gorm.DB {
	if filter.Status != nil {
		query = query.Where("status = ?", string(*filter.Status))
	}

	if filter.Priority != nil {
		query = query.Where("priority = ?", string(*filter.Priority))
	}

	return query
}

// applySorting はソート条件を適用
func (r *todoRepositoryImpl) applySorting(query *gorm.DB, filter *repository.TodoFilter) *gorm.DB {
	var orderClause string

	switch filter.SortBy {
	case repository.SortByCreatedAt:
		orderClause = "created_at"
	case repository.SortByUpdatedAt:
		orderClause = "updated_at"
	case repository.SortByDueDate:
		orderClause = "due_date"
	case repository.SortByPriority:
		orderClause = "priority"
	default:
		orderClause = "created_at"
	}

	if filter.SortOrder == repository.SortOrderAsc {
		orderClause += " ASC"
	} else {
		orderClause += " DESC"
	}

	return query.Order(orderClause)
}
