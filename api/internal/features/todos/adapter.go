package todos

import (
	"context"
	"strconv"

	"github.com/koyama0318/sorosoro/api/internal/domain/todos"
	"github.com/koyama0318/sorosoro/api/internal/features/todos/create"
	"github.com/koyama0318/sorosoro/api/internal/features/todos/list"
	todov1 "github.com/koyama0318/sorosoro/api/internal/infrastructure/protogen/todo/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Adapter integrates all TodoService methods
type Adapter struct {
	createUseCase *create.UseCase
	listUseCase   *list.UseCase
	todov1.UnimplementedTodoServiceServer
}

func NewAdapter(createUseCase *create.UseCase, listUseCase *list.UseCase) *Adapter {
	return &Adapter{
		createUseCase: createUseCase,
		listUseCase:   listUseCase,
	}
}

func (a *Adapter) CreateTodo(ctx context.Context, req *todov1.CreateTodoRequest) (*todov1.CreateTodoResponse, error) {
	// Extract user_id from context (should be set by authentication middleware)
	// For now, using a placeholder - this should be replaced with actual user ID from auth context
	userID := int64(1) // TODO: Get from auth context

	input := create.Input{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
	}

	output, err := a.createUseCase.Execute(ctx, input)
	if err != nil {
		return nil, err
	}

	return &todov1.CreateTodoResponse{
		Todo: a.toProto(output.Todo),
	}, nil
}

func (a *Adapter) GetTodoList(ctx context.Context, req *todov1.GetTodoListRequest) (*todov1.GetTodoListResponse, error) {
	// Parse user_id from request
	userID, err := strconv.ParseInt(req.UserId, 10, 64)
	if err != nil {
		return nil, err
	}

	input := list.Input{
		UserID: userID,
	}

	output, err := a.listUseCase.Execute(ctx, input)
	if err != nil {
		return nil, err
	}

	todoList := make([]*todov1.Todo, 0, len(output.Todos))
	for _, todo := range output.Todos {
		todoList = append(todoList, a.toProto(todo))
	}

	return &todov1.GetTodoListResponse{
		TodoList: todoList,
	}, nil
}

func (a *Adapter) toProto(todo *todos.Todo) *todov1.Todo {
	return &todov1.Todo{
		Id:          strconv.FormatInt(todo.ID, 10),
		UserId:      strconv.FormatInt(todo.UserID, 10),
		Title:       todo.Title.String(),
		Description: todo.Description.String(),
		Completed:   todo.Completed,
		CreatedAt:   timestamppb.New(todo.CreatedAt),
		UpdatedAt:   timestamppb.New(todo.UpdatedAt),
	}
}
