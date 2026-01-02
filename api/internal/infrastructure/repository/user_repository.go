package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/koyama0318/sorosoro/api/internal/domain/users"
	"github.com/koyama0318/sorosoro/api/internal/infrastructure/sqlc"
)

// UserRepository implements users.Repository
type UserRepository struct {
	queries *sqlc.Queries
}

// UserQueryService implements users.QueryService
type UserQueryService struct {
	queries *sqlc.Queries
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		queries: sqlc.New(db),
	}
}

func NewUserQueryService(db *sql.DB) *UserQueryService {
	return &UserQueryService{
		queries: sqlc.New(db),
	}
}

// Save persists a user aggregate (create or update)
func (r *UserRepository) Save(ctx context.Context, user *users.User) error {
	// Check if user exists
	existing, err := r.queries.GetUserByID(ctx, user.ID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if errors.Is(err, sql.ErrNoRows) {
		// Create new user
		_, err = r.queries.CreateUser(ctx, sqlc.CreateUserParams{
			CognitoSub: user.CognitoSub.String(),
			Email:      user.Email.String(),
			Name:       user.Name.String(),
		})
		return err
	}

	// Update existing user
	if existing.Name != user.Name.String() {
		_, err = r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
			Name: user.Name.String(),
			ID:   user.ID,
		})
	}
	return err
}

// FindByID retrieves a user aggregate by ID
func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*users.User, error) {
	user, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return r.toDomain(user)
}

// Delete removes a user aggregate
func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	// Soft delete by setting deleted_at
	// Note: sqlc doesn't have a DeleteUser query, so this would need to be added
	return errors.New("delete not implemented")
}

// FindByCognitoSub retrieves a user by Cognito Sub (QueryService implementation)
func (q *UserQueryService) FindByCognitoSub(ctx context.Context, cognitoSub users.CognitoSub) (*users.User, error) {
	user, err := q.queries.GetUserByCognitoSub(ctx, cognitoSub.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return q.toDomain(user)
}

func (r *UserRepository) toDomain(user sqlc.User) (*users.User, error) {
	cognitoSub, err := users.NewCognitoSub(user.CognitoSub)
	if err != nil {
		return nil, err
	}

	email, err := users.NewEmail(user.Email)
	if err != nil {
		return nil, err
	}

	name, err := users.NewName(user.Name)
	if err != nil {
		return nil, err
	}

	return users.NewUser(
		user.ID,
		cognitoSub,
		email,
		name,
		user.CreatedAt,
		user.UpdatedAt,
	), nil
}

func (q *UserQueryService) toDomain(user sqlc.User) (*users.User, error) {
	cognitoSub, err := users.NewCognitoSub(user.CognitoSub)
	if err != nil {
		return nil, err
	}

	email, err := users.NewEmail(user.Email)
	if err != nil {
		return nil, err
	}

	name, err := users.NewName(user.Name)
	if err != nil {
		return nil, err
	}

	return users.NewUser(
		user.ID,
		cognitoSub,
		email,
		name,
		user.CreatedAt,
		user.UpdatedAt,
	), nil
}
