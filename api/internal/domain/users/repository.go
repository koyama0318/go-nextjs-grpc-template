package users

import "context"

// Repository defines the interface for user data access
type Repository interface {
	// FindByCognitoSub retrieves a user by Cognito Sub
	FindByCognitoSub(ctx context.Context, cognitoSub CognitoSub) (*User, error)

	// FindByID retrieves a user by ID
	FindByID(ctx context.Context, id int64) (*User, error)

	// Create creates a new user
	Create(ctx context.Context, cognitoSub CognitoSub, email Email, name Name) (*User, error)

	// Update updates a user's name
	Update(ctx context.Context, id int64, name Name) (*User, error)
}
