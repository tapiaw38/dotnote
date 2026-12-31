package terminal

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=configure.go -destination=mocks/configure_mock.go -package=mocks

type (
	ConfigureUsecase interface {
		Execute(context.Context, ConfigureInput) (*ConfigureOutput, apperrors.ApplicationError)
	}
	configureUsecase struct{ contextFactory appcontext.Factory }
	ConfigureInput   struct{ Enabled bool }
	ConfigureOutput  struct {
		Data StateOutputData `json:"data"`
	}
)

func NewConfigureUsecase(factory appcontext.Factory) ConfigureUsecase {
	return &configureUsecase{contextFactory: factory}
}

func (u *configureUsecase) Execute(ctx context.Context, input ConfigureInput) (*ConfigureOutput, apperrors.ApplicationError) {
	if err := u.contextFactory().Repositories.Terminal.Save(input.Enabled); err != nil {
		return nil, apperrors.NewApplicationError(mappings.TerminalSettingsSaveError, err)
	}
	return &ConfigureOutput{Data: StateOutputData{Enabled: input.Enabled}}, nil
}
