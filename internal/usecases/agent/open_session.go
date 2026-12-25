package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=open_session.go -destination=mocks/open_session_mock.go -package=mocks

type (
	OpenSessionUsecase interface {
		Execute(context.Context, OpenSessionInput) (*OpenSessionOutput, apperrors.ApplicationError)
	}

	openSessionUsecase struct {
		contextFactory appcontext.Factory
	}

	OpenSessionInput struct{}

	OpenSessionOutput struct {
		Data string `json:"data"`
	}
)

func NewOpenSessionUsecase(contextFactory appcontext.Factory) OpenSessionUsecase {
	return &openSessionUsecase{contextFactory: contextFactory}
}

func (u *openSessionUsecase) Execute(ctx context.Context, input OpenSessionInput) (*OpenSessionOutput, apperrors.ApplicationError) {
	return &OpenSessionOutput{Data: u.contextFactory().Agent.NewSession()}, nil
}
