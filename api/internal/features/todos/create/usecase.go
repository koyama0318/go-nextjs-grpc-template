package create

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
	UserID      int64
	Title       string
	Description string
}

type Output struct {
	Todo *todos.Todo
}

// Execute creates a new todo
func (uc *UseCase) Execute(ctx context.Context, input Input) (*Output, error) {
	// Validate and create value objects
	title, err := todos.NewTitle(input.Title)
	if err != nil {
		return nil, err
	}

	description, err := todos.NewDescription(input.Description)
	if err != nil {
		return nil, err
	}

	// Create new todo
	newTodo, err := uc.todoRepo.Create(ctx, input.UserID, title, description)
	if err != nil {
		return nil, err
	}

	return &Output{Todo: newTodo}, nil
}
