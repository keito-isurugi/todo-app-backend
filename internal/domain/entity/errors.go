package entity

import "errors"

// ドメインエラー定義
var (
	// バリデーションエラー
	ErrTitleRequired       = errors.New("title is required")
	ErrTitleTooLong        = errors.New("title must be 100 characters or less")
	ErrDescriptionTooLong  = errors.New("description must be 1000 characters or less")
	ErrInvalidStatus       = errors.New("invalid status value")
	ErrInvalidPriority     = errors.New("invalid priority value")

	// リソースエラー
	ErrTodoNotFound        = errors.New("todo not found")
	ErrTodoAlreadyExists   = errors.New("todo already exists")
)
