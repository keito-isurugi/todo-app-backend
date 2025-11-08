package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type TestStruct struct {
	Name     string `json:"name" validate:"required,min=3,max=20"`
	Email    string `json:"email" validate:"required,email"`
	Age      int    `json:"age" validate:"required,min=0,max=150"`
	Status   string `json:"status" validate:"required,oneof=active inactive"`
	Optional string `json:"optional" validate:"omitempty,min=5"`
}

func TestNewValidator(t *testing.T) {
	v := NewValidator()
	assert.NotNil(t, v)
	assert.NotNil(t, v.validator)
}

func TestCustomValidator_Validate(t *testing.T) {
	v := NewValidator()

	t.Run("valid struct", func(t *testing.T) {
		data := TestStruct{
			Name:   "John Doe",
			Email:  "john@example.com",
			Age:    30,
			Status: "active",
		}

		err := v.Validate(data)
		assert.NoError(t, err)
	})

	t.Run("missing required field", func(t *testing.T) {
		data := TestStruct{
			Email:  "john@example.com",
			Age:    30,
			Status: "active",
		}

		err := v.Validate(data)
		assert.Error(t, err)

		validationErr, ok := err.(ValidationErrors)
		assert.True(t, ok)
		assert.Len(t, validationErr.Errors, 1)
		assert.Equal(t, "name", validationErr.Errors[0].Field)
		assert.Contains(t, validationErr.Errors[0].Message, "required")
	})

	t.Run("invalid email", func(t *testing.T) {
		data := TestStruct{
			Name:   "John Doe",
			Email:  "invalid-email",
			Age:    30,
			Status: "active",
		}

		err := v.Validate(data)
		assert.Error(t, err)

		validationErr, ok := err.(ValidationErrors)
		assert.True(t, ok)
		assert.Len(t, validationErr.Errors, 1)
		assert.Equal(t, "email", validationErr.Errors[0].Field)
		assert.Contains(t, validationErr.Errors[0].Message, "email")
	})

	t.Run("min length violation", func(t *testing.T) {
		data := TestStruct{
			Name:   "Jo",
			Email:  "john@example.com",
			Age:    30,
			Status: "active",
		}

		err := v.Validate(data)
		assert.Error(t, err)

		validationErr, ok := err.(ValidationErrors)
		assert.True(t, ok)
		assert.Len(t, validationErr.Errors, 1)
		assert.Equal(t, "name", validationErr.Errors[0].Field)
		assert.Contains(t, validationErr.Errors[0].Message, "at least")
	})

	t.Run("max length violation", func(t *testing.T) {
		data := TestStruct{
			Name:   "This is a very long name that exceeds the maximum length",
			Email:  "john@example.com",
			Age:    30,
			Status: "active",
		}

		err := v.Validate(data)
		assert.Error(t, err)

		validationErr, ok := err.(ValidationErrors)
		assert.True(t, ok)
		assert.Len(t, validationErr.Errors, 1)
		assert.Equal(t, "name", validationErr.Errors[0].Field)
		assert.Contains(t, validationErr.Errors[0].Message, "at most")
	})

	t.Run("oneof violation", func(t *testing.T) {
		data := TestStruct{
			Name:   "John Doe",
			Email:  "john@example.com",
			Age:    30,
			Status: "invalid-status",
		}

		err := v.Validate(data)
		assert.Error(t, err)

		validationErr, ok := err.(ValidationErrors)
		assert.True(t, ok)
		assert.Len(t, validationErr.Errors, 1)
		assert.Equal(t, "status", validationErr.Errors[0].Field)
		assert.Contains(t, validationErr.Errors[0].Message, "one of")
	})

	t.Run("multiple errors", func(t *testing.T) {
		data := TestStruct{
			Name:   "",
			Email:  "invalid-email",
			Age:    200,
			Status: "invalid",
		}

		err := v.Validate(data)
		assert.Error(t, err)

		validationErr, ok := err.(ValidationErrors)
		assert.True(t, ok)
		assert.Len(t, validationErr.Errors, 4)
	})

	t.Run("optional field - empty is valid", func(t *testing.T) {
		data := TestStruct{
			Name:     "John Doe",
			Email:    "john@example.com",
			Age:      30,
			Status:   "active",
			Optional: "",
		}

		err := v.Validate(data)
		assert.NoError(t, err)
	})

	t.Run("optional field - with value", func(t *testing.T) {
		data := TestStruct{
			Name:     "John Doe",
			Email:    "john@example.com",
			Age:      30,
			Status:   "active",
			Optional: "valid value",
		}

		err := v.Validate(data)
		assert.NoError(t, err)
	})

	t.Run("optional field - invalid value", func(t *testing.T) {
		data := TestStruct{
			Name:     "John Doe",
			Email:    "john@example.com",
			Age:      30,
			Status:   "active",
			Optional: "bad",
		}

		err := v.Validate(data)
		assert.Error(t, err)

		validationErr, ok := err.(ValidationErrors)
		assert.True(t, ok)
		assert.Len(t, validationErr.Errors, 1)
		assert.Equal(t, "optional", validationErr.Errors[0].Field)
	})
}

func TestValidationErrors_Error(t *testing.T) {
	errors := ValidationErrors{
		Errors: []ValidationError{
			{Field: "name", Message: "This field is required"},
			{Field: "email", Message: "Must be a valid email address"},
		},
	}

	errorMsg := errors.Error()
	assert.Contains(t, errorMsg, "name: This field is required")
	assert.Contains(t, errorMsg, "email: Must be a valid email address")
}

func TestGetValidationErrors(t *testing.T) {
	t.Run("with ValidationErrors", func(t *testing.T) {
		validationErr := ValidationErrors{
			Errors: []ValidationError{
				{Field: "name", Message: "This field is required"},
			},
		}

		errors, ok := GetValidationErrors(validationErr)
		assert.True(t, ok)
		assert.Len(t, errors, 1)
		assert.Equal(t, "name", errors[0].Field)
	})

	t.Run("with standard error", func(t *testing.T) {
		standardErr := assert.AnError

		errors, ok := GetValidationErrors(standardErr)
		assert.False(t, ok)
		assert.Nil(t, errors)
	})

	t.Run("with nil error", func(t *testing.T) {
		errors, ok := GetValidationErrors(nil)
		assert.False(t, ok)
		assert.Nil(t, errors)
	})
}

func TestFormatFieldError(t *testing.T) {
	// formatFieldError は内部関数なので、
	// Validate経由でテスト済みだが、ここでは直接テストしない
	// （必要であればエクスポートして直接テストする）
}
