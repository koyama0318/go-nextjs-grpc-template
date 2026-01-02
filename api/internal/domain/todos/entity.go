package todos

import (
	"time"

	"github.com/google/uuid"
)

// Todo represents a todo item entity in the domain layer
type Todo struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Title       Title
	Description Description
	Completed   bool
	CompletedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewTodo creates a new Todo instance
func NewTodo(id, userID uuid.UUID, title Title, description Description, completed bool, completedAt *time.Time, createdAt, updatedAt time.Time) *Todo {
	return &Todo{
		ID:          id,
		UserID:      userID,
		Title:       title,
		Description: description,
		Completed:   completed,
		CompletedAt: completedAt,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}
}

// Complete marks the todo as completed
func (t *Todo) Complete() {
	if !t.Completed {
		t.Completed = true
		now := time.Now()
		t.CompletedAt = &now
		t.UpdatedAt = now
	}
}
