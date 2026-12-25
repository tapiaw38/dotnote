package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=close_session.go -destination=mocks/close_session_mock.go -package=mocks

type (
	CloseSessionUsecase interface {
		Execute(context.Context, CloseSessionInput) (*CloseSessionOutput, apperrors.ApplicationError)
	}

	closeSessionUsecase struct {
		contextFactory appcontext.Factory
	}

	CloseSessionInput struct {
		SessionID string
	}

	CloseSessionOutput struct{}
)

func NewCloseSessionUsecase(contextFactory appcontext.Factory) CloseSessionUsecase {
	return &closeSessionUsecase{contextFactory: contextFactory}
}

func (u *closeSessionUsecase) Execute(ctx context.Context, input CloseSessionInput) (*CloseSessionOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	app.Agent.DropSession(input.SessionID)
	app.Agent.Emit()
	return &CloseSessionOutput{}, nil
}
