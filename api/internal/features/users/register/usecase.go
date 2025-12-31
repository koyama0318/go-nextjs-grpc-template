package register

import (
	"context"

	"github.com/koyama0318/sorosoro/api/internal/domain/users"
)

type UseCase struct {
	userRepo users.Repository
}

func NewUseCase(userRepo users.Repository) *UseCase {
	return &UseCase{
		userRepo: userRepo,
	}
}

type Input struct {
	CognitoSub string
	Email      string
	Name       string
}

type Output struct {
	User *users.User
}

// Execute registers a user or retrieves existing user by cognito_sub
func (uc *UseCase) Execute(ctx context.Context, input Input) (*Output, error) {
	// Validate and create value objects
	cognitoSub, err := users.NewCognitoSub(input.CognitoSub)
	if err != nil {
		return nil, err
	}

	email, err := users.NewEmail(input.Email)
	if err != nil {
		return nil, err
	}

	name, err := users.NewName(input.Name)
	if err != nil {
		return nil, err
	}

	// Check if user already exists
	existingUser, err := uc.userRepo.FindByCognitoSub(ctx, cognitoSub)
	if err != nil {
		return nil, err
	}

	// If user exists, return it
	if existingUser != nil {
		return &Output{User: existingUser}, nil
	}

	// Create new user
	newUser, err := uc.userRepo.Create(ctx, cognitoSub, email, name)
	if err != nil {
		return nil, err
	}

	return &Output{User: newUser}, nil
}
