package account

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type (
	SetEndpointsUsecase interface {
		Execute(context.Context, SetEndpointsInput) (*EndpointsOutput, apperrors.ApplicationError)
	}

	setEndpointsUsecase struct{ contextFactory appcontext.Factory }

	SetEndpointsInput struct {
		CoreURL string
	}

	EndpointsOutput struct {
		Data EndpointsOutputData `json:"data"`
	}
)

func NewSetEndpointsUsecase(contextFactory appcontext.Factory) SetEndpointsUsecase {
	return &setEndpointsUsecase{contextFactory: contextFactory}
}

func (u *setEndpointsUsecase) Execute(_ context.Context, input SetEndpointsInput) (*EndpointsOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if app.Integrations == nil || app.Integrations.CloudAccount == nil {
		return nil, apperrors.NewApplicationError(mappings.AccountServiceUnreachableError, nil)
	}
	current := app.Integrations.CloudAccount.Endpoints().WithDefaults()
	endpoints := domain.CloudEndpoints{AuthURL: current.AuthURL, CoreURL: input.CoreURL}.WithDefaults()
	changed := endpoints.CoreURL != current.CoreURL
	if changed {
		endpoints.AuthURL = ""
	}
	if !endpoints.Valid() || !domain.ValidCoreURL(endpoints.CoreURL) {
		return nil, apperrors.NewApplicationError(mappings.AccountSettingsInvalidError, nil)
	}
	if changed {
		if err := app.Integrations.CloudAccount.SignOut(); err != nil {
			return nil, mapError(err)
		}
	}
	if app.Repositories != nil && app.Repositories.Cloud != nil {
		if err := app.Repositories.Cloud.Save(endpoints); err != nil {
			return nil, apperrors.NewApplicationError(mappings.AccountSettingsInvalidError, err)
		}
	}
	if err := app.Integrations.CloudAccount.SetEndpoints(endpoints); err != nil {
		return nil, mapError(err)
	}
	return &EndpointsOutput{Data: EndpointsOutputData{CoreURL: endpoints.CoreURL}}, nil
}
