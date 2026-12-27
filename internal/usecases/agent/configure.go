package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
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
		Enabled              bool
		Books                []string
		AllowProposals       bool
		DirectWrite          bool
		ShareCustomTemplates *bool
		RestoreOnLaunch      *bool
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
	permissions := []bool{input.DirectWrite}
	if input.ShareCustomTemplates != nil {
		permissions = append(permissions, *input.ShareCustomTemplates)
	}
	_, err := app.Agent.Configure(input.Enabled, input.Books, input.AllowProposals, input.RestoreOnLaunch, permissions...)
	if err != nil {
		return nil, engineError(err)
	}
	if !input.Enabled {
		app.Integrations.AgentSocket.Stop()
	} else if err := startSocket(app); err != nil {
		return nil, err
	}
	app.Agent.Emit()
	return &ConfigureOutput{Data: ToStateOutputData(app.Agent.Get())}, nil
}
