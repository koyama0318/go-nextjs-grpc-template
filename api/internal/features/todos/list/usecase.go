package list

import (
	"context"

	"github.com/koyama0318/sorosoro/api/internal/domain/todos"
)

type UseCase struct {
	todoRepo todos.Repository
}

func NewUseCase(todoRepo todos.Repository) *UseCase {
	return &UseCase{
		todoRepo: todoRepo,
	}
}

type Input struct {
	UserID int64
}

type Output struct {
	Todos []*todos.Todo
}

// Execute retrieves all todos for a user
func (uc *UseCase) Execute(ctx context.Context, input Input) (*Output, error) {
	todoList, err := uc.todoRepo.ListByUserID(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	return &Output{Todos: todoList}, nil
}
