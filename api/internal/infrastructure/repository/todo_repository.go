package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/koyama0318/sorosoro/api/internal/domain/todos"
	"github.com/koyama0318/sorosoro/api/internal/infrastructure/sqlc"
)

// TodoRepository implements todos.Repository
type TodoRepository struct {
	queries *sqlc.Queries
}

// TodoQueryService implements todos.QueryService
type TodoQueryService struct {
	queries *sqlc.Queries
}

func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{
		queries: sqlc.New(db),
	}
}

func NewTodoQueryService(db *sql.DB) *TodoQueryService {
	return &TodoQueryService{
		queries: sqlc.New(db),
	}
}

// Save persists a todo aggregate (create or update)
func (r *TodoRepository) Save(ctx context.Context, todo *todos.Todo) error {
	// Check if todo exists
	existing, err := r.queries.GetTodoByID(ctx, todo.ID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if errors.Is(err, sql.ErrNoRows) {
		// Create new todo
		_, err = r.queries.CreateTodo(ctx, sqlc.CreateTodoParams{
			UserID:      todo.UserID,
			Title:       todo.Title.String(),
			Description: sql.NullString{String: todo.Description.String(), Valid: !todo.Description.IsEmpty()},
			Completed:   todo.Completed,
		})
		return err
	}

	// Update existing todo
	if todo.Completed && !existing.Completed {
		// Mark as completed
		_, err = r.queries.CompleteTodo(ctx, todo.ID)
	} else {
		// Update title and description
		_, err = r.queries.UpdateTodo(ctx, sqlc.UpdateTodoParams{
			Title:       todo.Title.String(),
			Description: sql.NullString{String: todo.Description.String(), Valid: !todo.Description.IsEmpty()},
			ID:          todo.ID,
		})
	}
	return err
}

// FindByID retrieves a todo aggregate by ID
func (r *TodoRepository) FindByID(ctx context.Context, id uuid.UUID) (*todos.Todo, error) {
	todo, err := r.queries.GetTodoByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return r.toDomain(todo)
}

// Delete removes a todo aggregate
func (r *TodoRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeleteTodo(ctx, id)
}

// ListByUserID retrieves all todos for a user (QueryService implementation)
func (q *TodoQueryService) ListByUserID(ctx context.Context, userID uuid.UUID) ([]*todos.Todo, error) {
	todoList, err := q.queries.ListTodosByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]*todos.Todo, 0, len(todoList))
	for _, todo := range todoList {
		domainTodo, err := q.toDomain(todo)
		if err != nil {
			return nil, err
		}
		result = append(result, domainTodo)
	}

	return result, nil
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

func (q *TodoQueryService) toDomain(todo sqlc.Todo) (*todos.Todo, error) {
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
