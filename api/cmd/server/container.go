package main

import (
	"database/sql"

	createtodos "github.com/koyama0318/sorosoro/api/internal/features/todos/create"
	listtodos "github.com/koyama0318/sorosoro/api/internal/features/todos/list"
	registerusers "github.com/koyama0318/sorosoro/api/internal/features/users/register"
	"github.com/koyama0318/sorosoro/api/internal/infrastructure/repository"
)

// Container holds all application dependencies
type Container struct {
	UserRegisterAdapter *registerusers.Adapter
	TodoCreateAdapter   *createtodos.Adapter
	TodoListAdapter     *listtodos.Adapter
}

// NewContainer initializes and returns a new Container with all dependencies
func NewContainer(db *sql.DB) *Container {
	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	todoRepo := repository.NewTodoRepository(db)

	// Initialize query services
	userQuery := repository.NewUserQueryService(db)
	todoQuery := repository.NewTodoQueryService(db)

	// Initialize use cases
	registerUserUseCase := registerusers.NewUseCase(userRepo, userQuery)
	createTodoUseCase := createtodos.NewUseCase(todoRepo)
	listTodosUseCase := listtodos.NewUseCase(todoQuery)

	// Initialize adapters
	userRegisterAdapter := registerusers.NewAdapter(registerUserUseCase)
	todoCreateAdapter := createtodos.NewAdapter(createTodoUseCase)
	todoListAdapter := listtodos.NewAdapter(listTodosUseCase)

	return &Container{
		UserRegisterAdapter: userRegisterAdapter,
		TodoCreateAdapter:   todoCreateAdapter,
		TodoListAdapter:     todoListAdapter,
	}
}
