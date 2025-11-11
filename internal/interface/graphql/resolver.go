package graphql

import (
	"github.com/isurugikeito/todo-app-backend/internal/usecase"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	todoUsecase usecase.TodoUsecase
}

// NewResolver は新しいResolverを作成
func NewResolver(todoUsecase usecase.TodoUsecase) *Resolver {
	return &Resolver{
		todoUsecase: todoUsecase,
	}
}
