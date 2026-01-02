package users

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user entity in the domain layer
type User struct {
	ID         uuid.UUID
	CognitoSub CognitoSub
	Email      Email
	Name       Name
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NewUser creates a new User instance
func NewUser(id uuid.UUID, cognitoSub CognitoSub, email Email, name Name, createdAt, updatedAt time.Time) *User {
	return &User{
		ID:         id,
		CognitoSub: cognitoSub,
		Email:      email,
		Name:       name,
		CreatedAt:  createdAt,
		UpdatedAt:  updatedAt,
	}
}
