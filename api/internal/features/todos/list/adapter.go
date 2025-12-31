package list

import (
	"context"
	"strconv"

	"github.com/koyama0318/sorosoro/api/internal/domain/todos"
	todov1 "github.com/koyama0318/sorosoro/api/internal/infrastructure/protogen/todo/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Adapter struct {
	useCase *UseCase
	todov1.UnimplementedTodoServiceServer
}

func NewAdapter(useCase *UseCase) *Adapter {
	return &Adapter{
		useCase: useCase,
	}
}

func (a *Adapter) GetTodoList(ctx context.Context, req *todov1.GetTodoListRequest) (*todov1.GetTodoListResponse, error) {
	// Parse user_id from request
	userID, err := strconv.ParseInt(req.UserId, 10, 64)
	if err != nil {
		return nil, err
	}

	input := Input{
		UserID: userID,
	}

	output, err := a.useCase.Execute(ctx, input)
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
