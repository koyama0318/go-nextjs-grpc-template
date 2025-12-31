package todos

import "time"

// Todo represents a todo item entity in the domain layer
type Todo struct {
	ID          int64
	UserID      int64
	Title       Title
	Description Description
	Completed   bool
	CompletedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewTodo creates a new Todo instance
func NewTodo(id, userID int64, title Title, description Description, completed bool, completedAt *time.Time, createdAt, updatedAt time.Time) *Todo {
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
