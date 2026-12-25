package publish

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=get_state.go -destination=mocks/get_state_mock.go -package=mocks

type (
	GetStateUsecase interface {
		Execute(context.Context, GetStateInput) (*GetStateOutput, apperrors.ApplicationError)
	}

	getStateUsecase struct {
		contextFactory appcontext.Factory
	}

	GetStateInput struct{}

	GetStateOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewGetStateUsecase(contextFactory appcontext.Factory) GetStateUsecase {
	return &getStateUsecase{contextFactory: contextFactory}
}

func (u *getStateUsecase) Execute(ctx context.Context, input GetStateInput) (*GetStateOutput, apperrors.ApplicationError) {
	return &GetStateOutput{Data: StateOutputData{Configured: isConnected(u.contextFactory())}}, nil
}
