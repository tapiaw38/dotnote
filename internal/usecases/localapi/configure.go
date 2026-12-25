package localapi

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=configure.go -destination=mocks/configure_mock.go -package=mocks

type (
	ConfigureUsecase interface {
		Execute(context.Context, ConfigureInput) (*ConfigureOutput, apperrors.ApplicationError)
	}

	configureUsecase struct {
		contextFactory appcontext.Factory
	}

	ConfigureInput struct {
		Enabled  bool
		Port     int
		ReadOnly bool
	}

	ConfigureOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewConfigureUsecase(contextFactory appcontext.Factory) ConfigureUsecase {
	return &configureUsecase{contextFactory: contextFactory}
}

func (u *configureUsecase) Execute(ctx context.Context, input ConfigureInput) (*ConfigureOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	port := input.Port
	if !input.Enabled && port == 0 {
		port = app.Repositories.LocalAPI.Load().Port
	}
	if input.Enabled && !(domain.LocalAPISettings{Port: port}).ValidPort() {
		return nil, apperrors.NewApplicationError(mappings.APIPortInvalidError, nil)
	}
	if port == 0 {
		port = domain.DefaultLocalAPIPort
	}
	if input.Enabled {
		if err := ensureToken(app); err != nil {
			return nil, err
		}
	}
	if err := app.Integrations.LocalAPI.Stop(); err != nil {
		return nil, apperrors.NewApplicationError(mappings.APIListenError, err)
	}
	settings := domain.LocalAPISettings{Enabled: input.Enabled, Port: port, ReadOnly: input.ReadOnly}
	if err := app.Repositories.LocalAPI.Save(settings); err != nil {
		return nil, apperrors.NewApplicationError(mappings.APISettingsSaveError, err)
	}
	if err := start(app, settings); err != nil {
		return nil, err
	}
	return &ConfigureOutput{Data: currentState(app)}, nil
}
