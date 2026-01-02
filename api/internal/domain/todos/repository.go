package todos

import (
	"context"

	"github.com/google/uuid"
)

// Repository defines the interface for todo aggregate persistence
// Following DDD repository pattern: only Save and Delete
type Repository interface {
	// Save persists a todo aggregate (create or update)
	Save(ctx context.Context, todo *Todo) error

	// FindByID retrieves a todo aggregate by ID (for aggregate reconstruction)
	FindByID(ctx context.Context, id uuid.UUID) (*Todo, error)

	// Delete removes a todo aggregate
	Delete(ctx context.Context, id uuid.UUID) error
}

// QueryService defines the interface for todo queries
// Separated from Repository following CQRS pattern
type QueryService interface {
	// ListByUserID retrieves all todos for a user
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]*Todo, error)
}
