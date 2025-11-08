package errors

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewAppError(t *testing.T) {
	err := NewAppError(ErrCodeBadRequest, "test error", http.StatusBadRequest)

	assert.Equal(t, ErrCodeBadRequest, err.Code)
	assert.Equal(t, "test error", err.Message)
	assert.Equal(t, http.StatusBadRequest, err.StatusCode)
	assert.Nil(t, err.Err)
	assert.Nil(t, err.Details)
}

func TestAppError_Error(t *testing.T) {
	t.Run("without underlying error", func(t *testing.T) {
		err := NewAppError(ErrCodeBadRequest, "test error", http.StatusBadRequest)
		assert.Equal(t, "BAD_REQUEST: test error", err.Error())
	})

	t.Run("with underlying error", func(t *testing.T) {
		underlying := errors.New("underlying error")
		err := NewAppError(ErrCodeBadRequest, "test error", http.StatusBadRequest).WithError(underlying)
		assert.Equal(t, "BAD_REQUEST: test error (caused by: underlying error)", err.Error())
	})
}

func TestAppError_WithError(t *testing.T) {
	underlying := errors.New("underlying error")
	err := NewAppError(ErrCodeBadRequest, "test error", http.StatusBadRequest).WithError(underlying)

	assert.Equal(t, underlying, err.Err)
	assert.Equal(t, underlying, errors.Unwrap(err))
}

func TestAppError_WithDetails(t *testing.T) {
	details := map[string]interface{}{
		"field": "email",
		"value": "invalid",
	}
	err := NewAppError(ErrCodeValidation, "validation failed", http.StatusUnprocessableEntity).WithDetails(details)

	assert.Equal(t, details, err.Details)
}

func TestPreDefinedErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        *AppError
		code       ErrorCode
		statusCode int
	}{
		{
			name:       "BadRequest",
			err:        NewBadRequestError("bad request"),
			code:       ErrCodeBadRequest,
			statusCode: http.StatusBadRequest,
		},
		{
			name:       "Unauthorized",
			err:        NewUnauthorizedError("unauthorized"),
			code:       ErrCodeUnauthorized,
			statusCode: http.StatusUnauthorized,
		},
		{
			name:       "Forbidden",
			err:        NewForbiddenError("forbidden"),
			code:       ErrCodeForbidden,
			statusCode: http.StatusForbidden,
		},
		{
			name:       "NotFound",
			err:        NewNotFoundError("not found"),
			code:       ErrCodeNotFound,
			statusCode: http.StatusNotFound,
		},
		{
			name:       "Conflict",
			err:        NewConflictError("conflict"),
			code:       ErrCodeConflict,
			statusCode: http.StatusConflict,
		},
		{
			name:       "Validation",
			err:        NewValidationError("validation failed"),
			code:       ErrCodeValidation,
			statusCode: http.StatusUnprocessableEntity,
		},
		{
			name:       "Internal",
			err:        NewInternalError("internal error"),
			code:       ErrCodeInternal,
			statusCode: http.StatusInternalServerError,
		},
		{
			name:       "NotImplemented",
			err:        NewNotImplementedError("not implemented"),
			code:       ErrCodeNotImplemented,
			statusCode: http.StatusNotImplemented,
		},
		{
			name:       "ServiceUnavailable",
			err:        NewServiceUnavailableError("service unavailable"),
			code:       ErrCodeServiceUnavailable,
			statusCode: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.code, tt.err.Code)
			assert.Equal(t, tt.statusCode, tt.err.StatusCode)
		})
	}
}

func TestGetStatusCode(t *testing.T) {
	t.Run("nil error", func(t *testing.T) {
		code := GetStatusCode(nil)
		assert.Equal(t, http.StatusOK, code)
	})

	t.Run("AppError", func(t *testing.T) {
		err := NewNotFoundError("not found")
		code := GetStatusCode(err)
		assert.Equal(t, http.StatusNotFound, code)
	})

	t.Run("standard error", func(t *testing.T) {
		err := errors.New("standard error")
		code := GetStatusCode(err)
		assert.Equal(t, http.StatusInternalServerError, code)
	})

	t.Run("wrapped AppError", func(t *testing.T) {
		appErr := NewBadRequestError("bad request")
		wrapped := errors.New("wrapped: " + appErr.Error())
		// 注: errors.New()でラップすると、errors.As()では検出できない
		code := GetStatusCode(wrapped)
		assert.Equal(t, http.StatusInternalServerError, code)
	})
}

func TestGetErrorResponse(t *testing.T) {
	t.Run("nil error", func(t *testing.T) {
		resp := GetErrorResponse(nil)
		assert.Nil(t, resp)
	})

	t.Run("AppError without details", func(t *testing.T) {
		err := NewNotFoundError("todo not found")
		resp := GetErrorResponse(err)

		assert.Equal(t, ErrCodeNotFound, resp["code"])
		assert.Equal(t, "todo not found", resp["message"])
		assert.Nil(t, resp["details"])
	})

	t.Run("AppError with details", func(t *testing.T) {
		details := map[string]interface{}{
			"id": "123",
		}
		err := NewValidationError("validation failed").WithDetails(details)
		resp := GetErrorResponse(err)

		assert.Equal(t, ErrCodeValidation, resp["code"])
		assert.Equal(t, "validation failed", resp["message"])
		assert.Equal(t, details, resp["details"])
	})

	t.Run("standard error", func(t *testing.T) {
		err := errors.New("standard error")
		resp := GetErrorResponse(err)

		assert.Equal(t, ErrCodeInternal, resp["code"])
		assert.Equal(t, "An unexpected error occurred", resp["message"])
	})
}
