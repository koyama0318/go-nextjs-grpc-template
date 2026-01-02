package listtodos

import (
	"context"

	"github.com/google/uuid"
	"github.com/koyama0318/sorosoro/api/internal/domain/todos"
)

type UseCase struct {
	todoQuery todos.QueryService
}

func NewUseCase(todoQuery todos.QueryService) *UseCase {
	return &UseCase{
		todoQuery: todoQuery,
	}
}

type Input struct {
	UserID uuid.UUID
}

type Output struct {
	Todos []*todos.Todo
}

// Execute retrieves all todos for a user
func (uc *UseCase) Execute(ctx context.Context, input Input) (*Output, error) {
	todoList, err := uc.todoQuery.ListByUserID(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	return &Output{Todos: todoList}, nil
}
