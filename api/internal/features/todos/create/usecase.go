package createtodos

import (
	"context"
	"time"

	"github.com/google/uuid"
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
	UserID      uuid.UUID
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

	// Create new todo aggregate
	now := time.Now()
	newTodo := todos.NewTodo(
		uuid.New(), // Generate new ID
		input.UserID,
		title,
		description,
		false, // not completed
		nil,   // no completed_at
		now,
		now,
	)

	// Persist the aggregate
	if err := uc.todoRepo.Save(ctx, newTodo); err != nil {
		return nil, err
	}

	return &Output{Todo: newTodo}, nil
}
