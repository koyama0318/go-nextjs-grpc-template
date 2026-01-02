package users

import (
	"context"

	"github.com/google/uuid"
)

// Repository defines the interface for user aggregate persistence
// Following DDD repository pattern: only Save and Delete
type Repository interface {
	// Save persists a user aggregate (create or update)
	Save(ctx context.Context, user *User) error

	// FindByID retrieves a user aggregate by ID (for aggregate reconstruction)
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)

	// Delete removes a user aggregate
	Delete(ctx context.Context, id uuid.UUID) error
}

// QueryService defines the interface for user queries
// Separated from Repository following CQRS pattern
type QueryService interface {
	// FindByCognitoSub retrieves a user by Cognito Sub
	FindByCognitoSub(ctx context.Context, cognitoSub CognitoSub) (*User, error)
}
