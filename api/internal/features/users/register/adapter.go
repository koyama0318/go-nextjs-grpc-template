package register

import (
	"context"
	"strconv"

	userv1 "github.com/koyama0318/sorosoro/api/internal/infrastructure/protogen/user/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Adapter struct {
	useCase *UseCase
	userv1.UnimplementedUserServiceServer
}

func NewAdapter(useCase *UseCase) *Adapter {
	return &Adapter{
		useCase: useCase,
	}
}

func (a *Adapter) RegisterUser(ctx context.Context, req *userv1.RegisterUserRequest) (*userv1.RegisterUserResponse, error) {
	input := Input{
		CognitoSub: req.CognitoSub,
		Email:      req.Email,
		Name:       req.Name,
	}

	output, err := a.useCase.Execute(ctx, input)
	if err != nil {
		return nil, err
	}

	return &userv1.RegisterUserResponse{
		User: &userv1.User{
			Id:         strconv.FormatInt(output.User.ID, 10),
			CognitoSub: output.User.CognitoSub.String(),
			Email:      output.User.Email.String(),
			Name:       output.User.Name.String(),
			CreatedAt:  timestamppb.New(output.User.CreatedAt),
			UpdatedAt:  timestamppb.New(output.User.UpdatedAt),
		},
	}, nil
}
