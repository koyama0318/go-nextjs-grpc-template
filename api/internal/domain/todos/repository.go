package todos

import "context"

// Repository defines the interface for todo data access
type Repository interface {
	// FindByID retrieves a todo by ID
	FindByID(ctx context.Context, id int64) (*Todo, error)

	// ListByUserID retrieves all todos for a user
	ListByUserID(ctx context.Context, userID int64) ([]*Todo, error)

	// Create creates a new todo
	Create(ctx context.Context, userID int64, title Title, description Description) (*Todo, error)

	// Update updates a todo's title and description
	Update(ctx context.Context, id int64, title Title, description Description) (*Todo, error)

	// Complete marks a todo as completed
	Complete(ctx context.Context, id int64) (*Todo, error)

	// Delete soft deletes a todo
	Delete(ctx context.Context, id int64) error
}
