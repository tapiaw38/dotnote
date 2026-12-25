package localapi

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=start_saved.go -destination=mocks/start_saved_mock.go -package=mocks

type (
	StartSavedUsecase interface {
		Execute(context.Context, StartSavedInput) (*StartSavedOutput, apperrors.ApplicationError)
	}

	startSavedUsecase struct {
		contextFactory appcontext.Factory
	}

	StartSavedInput struct{}

	StartSavedOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewStartSavedUsecase(contextFactory appcontext.Factory) StartSavedUsecase {
	return &startSavedUsecase{contextFactory: contextFactory}
}

func (u *startSavedUsecase) Execute(ctx context.Context, input StartSavedInput) (*StartSavedOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	settings := app.Repositories.LocalAPI.Load()
	if settings.Enabled && app.Integrations.LocalAPI.Address() == "" {
		if err := ensureToken(app); err != nil {
			return nil, err
		}
		if err := start(app, settings); err != nil {
			return nil, err
		}
	}
	return &StartSavedOutput{Data: currentState(app)}, nil
}
