package registerusers

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/koyama0318/sorosoro/api/internal/domain/users"
)

type UseCase struct {
	userRepo  users.Repository
	userQuery users.QueryService
}

func NewUseCase(userRepo users.Repository, userQuery users.QueryService) *UseCase {
	return &UseCase{
		userRepo:  userRepo,
		userQuery: userQuery,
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

	// Check if user already exists (using QueryService)
	existingUser, err := uc.userQuery.FindByCognitoSub(ctx, cognitoSub)
	if err != nil {
		return nil, err
	}

	// If user exists, return it
	if existingUser != nil {
		return &Output{User: existingUser}, nil
	}

	// Create new user aggregate
	now := time.Now()
	newUser := users.NewUser(
		uuid.New(), // Generate new ID
		cognitoSub,
		email,
		name,
		now,
		now,
	)

	// Persist the aggregate
	if err := uc.userRepo.Save(ctx, newUser); err != nil {
		return nil, err
	}

	return &Output{User: newUser}, nil
}
