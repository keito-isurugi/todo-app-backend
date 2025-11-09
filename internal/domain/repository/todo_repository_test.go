package repository

import (
	"testing"

	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
	"github.com/stretchr/testify/assert"
)

func TestNewTodoFilter(t *testing.T) {
	filter := NewTodoFilter()

	assert.Equal(t, "createdAt", filter.SortBy)
	assert.Equal(t, "desc", filter.SortOrder)
	assert.Equal(t, 20, filter.Limit)
	assert.Equal(t, 0, filter.Offset)
}

func TestTodoFilter_Validate(t *testing.T) {
	validStatus := entity.TodoStatusTodo
	invalidStatus := entity.TodoStatus("INVALID")
	validPriority := entity.TodoPriorityHigh
	invalidPriority := entity.TodoPriority("INVALID")

	tests := []struct {
		name    string
		filter  *TodoFilter
		wantErr error
	}{
		{
			name: "valid filter with all fields",
			filter: &TodoFilter{
				Status:    &validStatus,
				Priority:  &validPriority,
				SortBy:    "createdAt",
				SortOrder: "desc",
				Limit:     20,
				Offset:    0,
			},
			wantErr: nil,
		},
		{
			name: "valid filter with minimal fields",
			filter: &TodoFilter{
				Limit:  10,
				Offset: 0,
			},
			wantErr: nil,
		},
		{
			name: "invalid status",
			filter: &TodoFilter{
				Status: &invalidStatus,
				Limit:  20,
			},
			wantErr: entity.ErrInvalidStatus,
		},
		{
			name: "invalid priority",
			filter: &TodoFilter{
				Priority: &invalidPriority,
				Limit:    20,
			},
			wantErr: entity.ErrInvalidPriority,
		},
		{
			name: "invalid sortBy",
			filter: &TodoFilter{
				SortBy: "invalidField",
				Limit:  20,
			},
			wantErr: ErrInvalidSortBy,
		},
		{
			name: "invalid sortOrder",
			filter: &TodoFilter{
				SortBy:    "createdAt",
				SortOrder: "invalid",
				Limit:     20,
			},
			wantErr: ErrInvalidSortOrder,
		},
		{
			name: "negative limit",
			filter: &TodoFilter{
				Limit: -1,
			},
			wantErr: ErrInvalidLimit,
		},
		{
			name: "limit too large",
			filter: &TodoFilter{
				Limit: 101,
			},
			wantErr: ErrInvalidLimit,
		},
		{
			name: "negative offset",
			filter: &TodoFilter{
				Limit:  20,
				Offset: -1,
			},
			wantErr: ErrInvalidOffset,
		},
		{
			name: "valid sortBy updatedAt",
			filter: &TodoFilter{
				SortBy:    "updatedAt",
				SortOrder: "asc",
				Limit:     20,
			},
			wantErr: nil,
		},
		{
			name: "valid sortBy dueDate",
			filter: &TodoFilter{
				SortBy:    "dueDate",
				SortOrder: "desc",
				Limit:     20,
			},
			wantErr: nil,
		},
		{
			name: "valid sortBy priority",
			filter: &TodoFilter{
				SortBy:    "priority",
				SortOrder: "desc",
				Limit:     20,
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.filter.Validate()
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTodoFilter_SetDefaults(t *testing.T) {
	t.Run("sets all defaults when empty", func(t *testing.T) {
		filter := &TodoFilter{}
		filter.SetDefaults()

		assert.Equal(t, "createdAt", filter.SortBy)
		assert.Equal(t, "desc", filter.SortOrder)
		assert.Equal(t, 20, filter.Limit)
	})

	t.Run("keeps existing values", func(t *testing.T) {
		filter := &TodoFilter{
			SortBy:    "updatedAt",
			SortOrder: "asc",
			Limit:     50,
			Offset:    10,
		}
		filter.SetDefaults()

		assert.Equal(t, "updatedAt", filter.SortBy)
		assert.Equal(t, "asc", filter.SortOrder)
		assert.Equal(t, 50, filter.Limit)
		assert.Equal(t, 10, filter.Offset)
	})

	t.Run("caps limit at 100", func(t *testing.T) {
		filter := &TodoFilter{
			Limit: 150,
		}
		filter.SetDefaults()

		assert.Equal(t, 100, filter.Limit)
	})

	t.Run("sets default sortBy when empty", func(t *testing.T) {
		filter := &TodoFilter{
			SortOrder: "asc",
		}
		filter.SetDefaults()

		assert.Equal(t, "createdAt", filter.SortBy)
	})

	t.Run("sets default sortOrder when empty", func(t *testing.T) {
		filter := &TodoFilter{
			SortBy: "updatedAt",
		}
		filter.SetDefaults()

		assert.Equal(t, "desc", filter.SortOrder)
	})

	t.Run("sets default limit when zero", func(t *testing.T) {
		filter := &TodoFilter{
			Limit: 0,
		}
		filter.SetDefaults()

		assert.Equal(t, 20, filter.Limit)
	})
}
