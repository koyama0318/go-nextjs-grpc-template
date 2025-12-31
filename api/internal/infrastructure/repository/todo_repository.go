package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/koyama0318/sorosoro/api/internal/domain/todos"
	"github.com/koyama0318/sorosoro/api/internal/infrastructure/sqlc"
)

type TodoRepository struct {
	queries *sqlc.Queries
}

func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{
		queries: sqlc.New(db),
	}
}

func (r *TodoRepository) FindByID(ctx context.Context, id int64) (*todos.Todo, error) {
	todo, err := r.queries.GetTodoByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Todo not found
		}
		return nil, err
	}

	return r.toDomain(todo)
}

func (r *TodoRepository) ListByUserID(ctx context.Context, userID int64) ([]*todos.Todo, error) {
	todoList, err := r.queries.ListTodosByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]*todos.Todo, 0, len(todoList))
	for _, todo := range todoList {
		domainTodo, err := r.toDomain(todo)
		if err != nil {
			return nil, err
		}
		result = append(result, domainTodo)
	}

	return result, nil
}

func (r *TodoRepository) Create(ctx context.Context, userID int64, title todos.Title, description todos.Description) (*todos.Todo, error) {
	todo, err := r.queries.CreateTodo(ctx, sqlc.CreateTodoParams{
		UserID:      userID,
		Title:       title.String(),
		Description: sql.NullString{String: description.String(), Valid: !description.IsEmpty()},
		Completed:   false,
	})
	if err != nil {
		return nil, err
	}

	return r.toDomain(todo)
}

func (r *TodoRepository) Update(ctx context.Context, id int64, title todos.Title, description todos.Description) (*todos.Todo, error) {
	todo, err := r.queries.UpdateTodo(ctx, sqlc.UpdateTodoParams{
		Title:       title.String(),
		Description: sql.NullString{String: description.String(), Valid: !description.IsEmpty()},
		ID:          id,
	})
	if err != nil {
		return nil, err
	}

	return r.toDomain(todo)
}

func (r *TodoRepository) Complete(ctx context.Context, id int64) (*todos.Todo, error) {
	todo, err := r.queries.CompleteTodo(ctx, id)
	if err != nil {
		return nil, err
	}

	return r.toDomain(todo)
}

func (r *TodoRepository) Delete(ctx context.Context, id int64) error {
	return r.queries.DeleteTodo(ctx, id)
}

func (r *TodoRepository) toDomain(todo sqlc.Todo) (*todos.Todo, error) {
	title, err := todos.NewTitle(todo.Title)
	if err != nil {
		return nil, err
	}

	description, err := todos.NewDescription(todo.Description.String)
	if err != nil {
		return nil, err
	}

	var completedAt *time.Time
	if todo.CompletedAt.Valid {
		completedAt = &todo.CompletedAt.Time
	}

	return todos.NewTodo(
		todo.ID,
		todo.UserID,
		title,
		description,
		todo.Completed,
		completedAt,
		todo.CreatedAt,
		todo.UpdatedAt,
	), nil
}
