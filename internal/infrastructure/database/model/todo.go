package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Todo はGORMのためのTODOモデル
type Todo struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Title       string         `gorm:"type:varchar(100);not null"`
	Description *string        `gorm:"type:text"`
	Status      string         `gorm:"type:varchar(20);not null;default:'TODO'"`
	Priority    string         `gorm:"type:varchar(10);not null;default:'MEDIUM'"`
	DueDate     *time.Time     `gorm:"type:timestamptz"`
	CreatedAt   time.Time      `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time      `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt   gorm.DeletedAt `gorm:"type:timestamptz;index"`
}

// TableName はテーブル名を指定
func (Todo) TableName() string {
	return "todos"
}
