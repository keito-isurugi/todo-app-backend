package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrorCode はエラーコードの型
type ErrorCode string

const (
	// クライアントエラー（4xx）
	ErrCodeBadRequest       ErrorCode = "BAD_REQUEST"
	ErrCodeUnauthorized     ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden        ErrorCode = "FORBIDDEN"
	ErrCodeNotFound         ErrorCode = "NOT_FOUND"
	ErrCodeConflict         ErrorCode = "CONFLICT"
	ErrCodeValidation       ErrorCode = "VALIDATION_ERROR"
	ErrCodeUnprocessable    ErrorCode = "UNPROCESSABLE_ENTITY"

	// サーバーエラー（5xx）
	ErrCodeInternal         ErrorCode = "INTERNAL_SERVER_ERROR"
	ErrCodeNotImplemented   ErrorCode = "NOT_IMPLEMENTED"
	ErrCodeServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"
)

// AppError はアプリケーション固有のエラー型
type AppError struct {
	Code       ErrorCode              `json:"code"`
	Message    string                 `json:"message"`
	Details    map[string]interface{} `json:"details,omitempty"`
	Err        error                  `json:"-"` // 元のエラー（JSONには含めない）
	StatusCode int                    `json:"-"` // HTTPステータスコード
}

// Error はerrorインターフェースの実装
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (caused by: %v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap は元のエラーを返す（errors.Unwrap対応）
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError は新しいAppErrorを作成
func NewAppError(code ErrorCode, message string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
	}
}

// WithError は元のエラーを設定
func (e *AppError) WithError(err error) *AppError {
	e.Err = err
	return e
}

// WithDetails は詳細情報を設定
func (e *AppError) WithDetails(details map[string]interface{}) *AppError {
	e.Details = details
	return e
}

// 事前定義されたエラー

// NewBadRequestError は400エラーを作成
func NewBadRequestError(message string) *AppError {
	return NewAppError(ErrCodeBadRequest, message, http.StatusBadRequest)
}

// NewUnauthorizedError は401エラーを作成
func NewUnauthorizedError(message string) *AppError {
	return NewAppError(ErrCodeUnauthorized, message, http.StatusUnauthorized)
}

// NewForbiddenError は403エラーを作成
func NewForbiddenError(message string) *AppError {
	return NewAppError(ErrCodeForbidden, message, http.StatusForbidden)
}

// NewNotFoundError は404エラーを作成
func NewNotFoundError(message string) *AppError {
	return NewAppError(ErrCodeNotFound, message, http.StatusNotFound)
}

// NewConflictError は409エラーを作成
func NewConflictError(message string) *AppError {
	return NewAppError(ErrCodeConflict, message, http.StatusConflict)
}

// NewValidationError は422エラーを作成
func NewValidationError(message string) *AppError {
	return NewAppError(ErrCodeValidation, message, http.StatusUnprocessableEntity)
}

// NewInternalError は500エラーを作成
func NewInternalError(message string) *AppError {
	return NewAppError(ErrCodeInternal, message, http.StatusInternalServerError)
}

// NewNotImplementedError は501エラーを作成
func NewNotImplementedError(message string) *AppError {
	return NewAppError(ErrCodeNotImplemented, message, http.StatusNotImplemented)
}

// NewServiceUnavailableError は503エラーを作成
func NewServiceUnavailableError(message string) *AppError {
	return NewAppError(ErrCodeServiceUnavailable, message, http.StatusServiceUnavailable)
}

// GetStatusCode はエラーからHTTPステータスコードを取得
func GetStatusCode(err error) int {
	if err == nil {
		return http.StatusOK
	}

	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.StatusCode
	}

	// AppError以外の場合は500
	return http.StatusInternalServerError
}

// GetErrorResponse はエラーからAPIレスポンス用の構造体を作成
func GetErrorResponse(err error) map[string]interface{} {
	if err == nil {
		return nil
	}

	var appErr *AppError
	if errors.As(err, &appErr) {
		response := map[string]interface{}{
			"code":    appErr.Code,
			"message": appErr.Message,
		}
		if appErr.Details != nil && len(appErr.Details) > 0 {
			response["details"] = appErr.Details
		}
		return response
	}

	// AppError以外の場合は汎用エラー
	return map[string]interface{}{
		"code":    ErrCodeInternal,
		"message": "An unexpected error occurred",
	}
}
