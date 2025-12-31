package users

import "time"

// User represents a user entity in the domain layer
type User struct {
	ID         int64
	CognitoSub CognitoSub
	Email      Email
	Name       Name
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NewUser creates a new User instance
func NewUser(id int64, cognitoSub CognitoSub, email Email, name Name, createdAt, updatedAt time.Time) *User {
	return &User{
		ID:         id,
		CognitoSub: cognitoSub,
		Email:      email,
		Name:       name,
		CreatedAt:  createdAt,
		UpdatedAt:  updatedAt,
	}
}
