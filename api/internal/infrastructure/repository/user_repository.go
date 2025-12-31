package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/koyama0318/sorosoro/api/internal/domain/users"
	"github.com/koyama0318/sorosoro/api/internal/infrastructure/sqlc"
)

type UserRepository struct {
	queries *sqlc.Queries
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		queries: sqlc.New(db),
	}
}

func (r *UserRepository) FindByCognitoSub(ctx context.Context, cognitoSub users.CognitoSub) (*users.User, error) {
	user, err := r.queries.GetUserByCognitoSub(ctx, cognitoSub.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // User not found
		}
		return nil, err
	}

	return r.toDomain(user)
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (*users.User, error) {
	user, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // User not found
		}
		return nil, err
	}

	return r.toDomain(user)
}

func (r *UserRepository) Create(ctx context.Context, cognitoSub users.CognitoSub, email users.Email, name users.Name) (*users.User, error) {
	user, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		CognitoSub: cognitoSub.String(),
		Email:      email.String(),
		Name:       name.String(),
	})
	if err != nil {
		return nil, err
	}

	return r.toDomain(user)
}

func (r *UserRepository) Update(ctx context.Context, id int64, name users.Name) (*users.User, error) {
	user, err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		Name: name.String(),
		ID:   id,
	})
	if err != nil {
		return nil, err
	}

	return r.toDomain(user)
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
