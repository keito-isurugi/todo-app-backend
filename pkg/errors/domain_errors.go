package errors

import (
	"errors"

	"github.com/isurugikeito/todo-app-backend/internal/domain/entity"
)

// ConvertDomainError はドメインエラーをAppErrorに変換
func ConvertDomainError(err error) *AppError {
	if err == nil {
		return nil
	}

	// 既にAppErrorの場合はそのまま返す
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}

	// ドメインエラーの変換
	switch {
	case errors.Is(err, entity.ErrTodoNotFound):
		return NewNotFoundError("TODO not found").WithError(err)
	case errors.Is(err, entity.ErrTitleRequired):
		return NewValidationError("Title is required").WithError(err)
	case errors.Is(err, entity.ErrTitleTooLong):
		return NewValidationError("Title must be 100 characters or less").WithError(err)
	case errors.Is(err, entity.ErrDescriptionTooLong):
		return NewValidationError("Description must be 1000 characters or less").WithError(err)
	case errors.Is(err, entity.ErrInvalidStatus):
		return NewValidationError("Invalid status value").WithError(err)
	case errors.Is(err, entity.ErrInvalidPriority):
		return NewValidationError("Invalid priority value").WithError(err)
	default:
		// 未知のエラーは500エラー
		return NewInternalError("An unexpected error occurred").WithError(err)
	}
}
