package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// バリデーション用の定数
const (
	// TodoTitleMinLength はタイトルの最小文字数
	TodoTitleMinLength = 1

	// TodoTitleMaxLength はタイトルの最大文字数
	TodoTitleMaxLength = 100

	// TodoDescriptionMaxLength は説明の最大文字数
	TodoDescriptionMaxLength = 1000
)

// TodoStatus はTODOのステータスを表す型
type TodoStatus string

// TodoStatus の定数定義
const (
	TodoStatusTodo       TodoStatus = "TODO"
	TodoStatusInProgress TodoStatus = "IN_PROGRESS"
	TodoStatusDone       TodoStatus = "DONE"
)

// String はTodoStatusを文字列に変換
func (s TodoStatus) String() string {
	return string(s)
}

// IsValid はTodoStatusが有効な値かどうかを検証
func (s TodoStatus) IsValid() bool {
	switch s {
	case TodoStatusTodo, TodoStatusInProgress, TodoStatusDone:
		return true
	}
	return false
}

// TodoPriority はTODOの優先度を表す型
type TodoPriority string

// TodoPriority の定数定義
const (
	TodoPriorityLow    TodoPriority = "LOW"
	TodoPriorityMedium TodoPriority = "MEDIUM"
	TodoPriorityHigh   TodoPriority = "HIGH"
)

// String はTodoPriorityを文字列に変換
func (p TodoPriority) String() string {
	return string(p)
}

// IsValid はTodoPriorityが有効な値かどうかを検証
func (p TodoPriority) IsValid() bool {
	switch p {
	case TodoPriorityLow, TodoPriorityMedium, TodoPriorityHigh:
		return true
	}
	return false
}

// PriorityValue は優先度を数値に変換（ソート用）
func (p TodoPriority) PriorityValue() int {
	switch p {
	case TodoPriorityLow:
		return 1
	case TodoPriorityMedium:
		return 2
	case TodoPriorityHigh:
		return 3
	default:
		return 0
	}
}

// Todo はTODOエンティティを表す
type Todo struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Title       string         `gorm:"type:varchar(100);not null" json:"title"`                   // 最大長: TodoTitleMaxLength
	Description *string        `gorm:"type:text" json:"description,omitempty"`                    // 最大長: TodoDescriptionMaxLength
	Status      TodoStatus     `gorm:"type:varchar(20);not null;default:'TODO'" json:"status"`    // デフォルト: TodoStatusTodo
	Priority    TodoPriority   `gorm:"type:varchar(10);not null;default:'MEDIUM'" json:"priority"` // デフォルト: TodoPriorityMedium
	DueDate     *time.Time     `gorm:"type:timestamptz" json:"dueDate,omitempty"`
	CreatedAt   time.Time      `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt   time.Time      `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName はテーブル名を指定（GORMの命名規則をオーバーライド）
func (Todo) TableName() string {
	return "todos"
}

// BeforeCreate はレコード作成前に実行されるフック
func (t *Todo) BeforeCreate(tx *gorm.DB) error {
	// IDが未設定の場合はUUIDを生成
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}

	// ステータスが未設定の場合はデフォルト値を設定
	if t.Status == "" {
		t.Status = TodoStatusTodo
	}

	// 優先度が未設定の場合はデフォルト値を設定
	if t.Priority == "" {
		t.Priority = TodoPriorityMedium
	}

	return nil
}

// IsCompleted はTODOが完了済みかどうかを判定
func (t *Todo) IsCompleted() bool {
	return t.Status == TodoStatusDone
}

// IsInProgress はTODOが進行中かどうかを判定
func (t *Todo) IsInProgress() bool {
	return t.Status == TodoStatusInProgress
}

// IsOverdue はTODOが期限切れかどうかを判定
func (t *Todo) IsOverdue() bool {
	if t.DueDate == nil {
		return false
	}
	return time.Now().After(*t.DueDate) && !t.IsCompleted()
}

// IsHighPriority はTODOが高優先度かどうかを判定
func (t *Todo) IsHighPriority() bool {
	return t.Priority == TodoPriorityHigh
}

// Validate はTODOエンティティのバリデーションを行う
func (t *Todo) Validate() error {
	// タイトルのバリデーション
	if len(t.Title) < TodoTitleMinLength {
		return ErrTitleRequired
	}
	if len(t.Title) > TodoTitleMaxLength {
		return ErrTitleTooLong
	}

	// 説明のバリデーション
	if t.Description != nil && len(*t.Description) > TodoDescriptionMaxLength {
		return ErrDescriptionTooLong
	}

	// ステータスのバリデーション
	if !t.Status.IsValid() {
		return ErrInvalidStatus
	}

	// 優先度のバリデーション
	if !t.Priority.IsValid() {
		return ErrInvalidPriority
	}

	return nil
}
