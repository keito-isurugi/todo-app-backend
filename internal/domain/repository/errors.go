package repository

import "errors"

// リポジトリエラー定義
var (
	// フィルタエラー
	ErrInvalidSortBy    = errors.New("invalid sortBy field")
	ErrInvalidSortOrder = errors.New("invalid sortOrder value, must be 'asc' or 'desc'")
	ErrInvalidLimit     = errors.New("invalid limit value, must be between 0 and 100")
	ErrInvalidOffset    = errors.New("invalid offset value, must be >= 0")

	// データベースエラー
	ErrDatabaseConnection = errors.New("database connection error")
	ErrDatabaseQuery      = errors.New("database query error")
	ErrTransactionFailed  = errors.New("transaction failed")
)
