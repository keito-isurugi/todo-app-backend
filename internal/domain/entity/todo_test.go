package entity

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestTodoStatus_IsValid(t *testing.T) {
	tests := []struct {
		name   string
		status TodoStatus
		want   bool
	}{
		{"valid TODO", TodoStatusTodo, true},
		{"valid IN_PROGRESS", TodoStatusInProgress, true},
		{"valid DONE", TodoStatusDone, true},
		{"invalid empty", TodoStatus(""), false},
		{"invalid INVALID", TodoStatus("INVALID"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.status.IsValid()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTodoPriority_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		priority TodoPriority
		want     bool
	}{
		{"valid LOW", TodoPriorityLow, true},
		{"valid MEDIUM", TodoPriorityMedium, true},
		{"valid HIGH", TodoPriorityHigh, true},
		{"invalid empty", TodoPriority(""), false},
		{"invalid INVALID", TodoPriority("INVALID"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.priority.IsValid()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTodoPriority_PriorityValue(t *testing.T) {
	tests := []struct {
		name     string
		priority TodoPriority
		want     int
	}{
		{"LOW priority", TodoPriorityLow, 1},
		{"MEDIUM priority", TodoPriorityMedium, 2},
		{"HIGH priority", TodoPriorityHigh, 3},
		{"invalid priority", TodoPriority("INVALID"), 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.priority.PriorityValue()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTodo_IsCompleted(t *testing.T) {
	todo := &Todo{Status: TodoStatusDone}
	assert.True(t, todo.IsCompleted())

	todo.Status = TodoStatusTodo
	assert.False(t, todo.IsCompleted())
}

func TestTodo_IsInProgress(t *testing.T) {
	todo := &Todo{Status: TodoStatusInProgress}
	assert.True(t, todo.IsInProgress())

	todo.Status = TodoStatusTodo
	assert.False(t, todo.IsInProgress())
}

func TestTodo_IsOverdue(t *testing.T) {
	now := time.Now()
	pastDate := now.Add(-24 * time.Hour)
	futureDate := now.Add(24 * time.Hour)

	tests := []struct {
		name    string
		todo    *Todo
		want    bool
	}{
		{
			name: "過去の期限でDONE",
			todo: &Todo{
				DueDate: &pastDate,
				Status:  TodoStatusDone,
			},
			want: false,
		},
		{
			name: "過去の期限でTODO",
			todo: &Todo{
				DueDate: &pastDate,
				Status:  TodoStatusTodo,
			},
			want: true,
		},
		{
			name: "未来の期限",
			todo: &Todo{
				DueDate: &futureDate,
				Status:  TodoStatusTodo,
			},
			want: false,
		},
		{
			name: "期限なし",
			todo: &Todo{
				DueDate: nil,
				Status:  TodoStatusTodo,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.todo.IsOverdue()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTodo_IsHighPriority(t *testing.T) {
	todo := &Todo{Priority: TodoPriorityHigh}
	assert.True(t, todo.IsHighPriority())

	todo.Priority = TodoPriorityMedium
	assert.False(t, todo.IsHighPriority())
}

func TestTodo_Validate(t *testing.T) {
	validTitle := "Valid Title"
	longTitle := string(make([]byte, 101))
	validDescription := "Valid Description"
	longDescription := string(make([]byte, 1001))

	tests := []struct {
		name    string
		todo    *Todo
		wantErr error
	}{
		{
			name: "valid todo",
			todo: &Todo{
				ID:       uuid.New(),
				Title:    validTitle,
				Status:   TodoStatusTodo,
				Priority: TodoPriorityMedium,
			},
			wantErr: nil,
		},
		{
			name: "empty title",
			todo: &Todo{
				Title:    "",
				Status:   TodoStatusTodo,
				Priority: TodoPriorityMedium,
			},
			wantErr: ErrTitleRequired,
		},
		{
			name: "title too long",
			todo: &Todo{
				Title:    longTitle,
				Status:   TodoStatusTodo,
				Priority: TodoPriorityMedium,
			},
			wantErr: ErrTitleTooLong,
		},
		{
			name: "description too long",
			todo: &Todo{
				Title:       validTitle,
				Description: &longDescription,
				Status:      TodoStatusTodo,
				Priority:    TodoPriorityMedium,
			},
			wantErr: ErrDescriptionTooLong,
		},
		{
			name: "invalid status",
			todo: &Todo{
				Title:    validTitle,
				Status:   TodoStatus("INVALID"),
				Priority: TodoPriorityMedium,
			},
			wantErr: ErrInvalidStatus,
		},
		{
			name: "invalid priority",
			todo: &Todo{
				Title:    validTitle,
				Status:   TodoStatusTodo,
				Priority: TodoPriority("INVALID"),
			},
			wantErr: ErrInvalidPriority,
		},
		{
			name: "valid with description",
			todo: &Todo{
				Title:       validTitle,
				Description: &validDescription,
				Status:      TodoStatusTodo,
				Priority:    TodoPriorityMedium,
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.todo.Validate()
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTodo_BeforeCreate(t *testing.T) {
	t.Run("sets default ID if not provided", func(t *testing.T) {
		todo := &Todo{
			Title:    "Test Todo",
			Status:   "",
			Priority: "",
		}

		err := todo.BeforeCreate(nil)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, todo.ID)
	})

	t.Run("keeps existing ID", func(t *testing.T) {
		existingID := uuid.New()
		todo := &Todo{
			ID:       existingID,
			Title:    "Test Todo",
			Status:   TodoStatusTodo,
			Priority: TodoPriorityMedium,
		}

		err := todo.BeforeCreate(nil)
		assert.NoError(t, err)
		assert.Equal(t, existingID, todo.ID)
	})

	t.Run("sets default status", func(t *testing.T) {
		todo := &Todo{
			Title:    "Test Todo",
			Priority: TodoPriorityMedium,
		}

		err := todo.BeforeCreate(nil)
		assert.NoError(t, err)
		assert.Equal(t, TodoStatusTodo, todo.Status)
	})

	t.Run("sets default priority", func(t *testing.T) {
		todo := &Todo{
			Title:  "Test Todo",
			Status: TodoStatusTodo,
		}

		err := todo.BeforeCreate(nil)
		assert.NoError(t, err)
		assert.Equal(t, TodoPriorityMedium, todo.Priority)
	})
}

func TestTodo_TableName(t *testing.T) {
	todo := &Todo{}
	assert.Equal(t, "todos", todo.TableName())
}
