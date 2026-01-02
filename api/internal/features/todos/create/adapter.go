package createtodos

import (
	"context"

	"github.com/google/uuid"
	"github.com/koyama0318/sorosoro/api/internal/domain/todos"
	"github.com/koyama0318/sorosoro/api/internal/infrastructure/middleware"
	todov1 "github.com/koyama0318/sorosoro/api/internal/infrastructure/protogen/todo/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Adapter struct {
	useCase *UseCase
}

func NewAdapter(useCase *UseCase) *Adapter {
	return &Adapter{
		useCase: useCase,
	}
}

func (a *Adapter) CreateTodo(ctx context.Context, req *todov1.CreateTodoRequest) (*todov1.CreateTodoResponse, error) {
	// Extract user_id from context (set by JWT authentication middleware)
	userSub, err := middleware.GetCognitoSubFromContext(ctx)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(userSub)
	if err != nil {
		return nil, err
	}

	input := Input{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
	}

	output, err := a.useCase.Execute(ctx, input)
	if err != nil {
		return nil, err
	}

	return &todov1.CreateTodoResponse{
		Todo: a.toProto(output.Todo),
	}, nil
}

func (a *Adapter) toProto(todo *todos.Todo) *todov1.Todo {
	return &todov1.Todo{
		Id:          todo.ID.String(),
		UserId:      todo.UserID.String(),
		Title:       todo.Title.String(),
		Description: todo.Description.String(),
		Completed:   todo.Completed,
		CreatedAt:   timestamppb.New(todo.CreatedAt),
		UpdatedAt:   timestamppb.New(todo.UpdatedAt),
	}
}
