package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=restore_saved.go -destination=mocks/restore_saved_mock.go -package=mocks

type (
	RestoreSavedUsecase interface {
		Execute(context.Context, RestoreSavedInput) (*RestoreSavedOutput, apperrors.ApplicationError)
	}

	restoreSavedUsecase struct {
		contextFactory appcontext.Factory
	}

	RestoreSavedInput struct{}

	RestoreSavedOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewRestoreSavedUsecase(contextFactory appcontext.Factory) RestoreSavedUsecase {
	return &restoreSavedUsecase{contextFactory: contextFactory}
}

func (u *restoreSavedUsecase) Execute(ctx context.Context, input RestoreSavedInput) (*RestoreSavedOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	state, err := app.Agent.RestoreSaved()
	if err != nil {
		return nil, engineError(err)
	}
	if state.Enabled {
		if err := startSocket(app, state.RestoreOnLaunch); err != nil {
			return nil, err
		}
	}
	return &RestoreSavedOutput{Data: ToStateOutputData(app.Agent.Get())}, nil
}
