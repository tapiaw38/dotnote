package account

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type (
	SignOutUsecase interface {
		Execute(context.Context, SignOutInput) (*SessionOutput, apperrors.ApplicationError)
	}

	signOutUsecase struct{ contextFactory appcontext.Factory }

	SignOutInput struct{}
)

func NewSignOutUsecase(contextFactory appcontext.Factory) SignOutUsecase {
	return &signOutUsecase{contextFactory: contextFactory}
}

func (u *signOutUsecase) Execute(context.Context, SignOutInput) (*SessionOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if app.Integrations == nil || app.Integrations.CloudAccount == nil {
		return nil, apperrors.NewApplicationError(mappings.AccountServiceUnreachableError, nil)
	}
	if err := app.Integrations.CloudAccount.SignOut(); err != nil {
		return nil, mapError(err)
	}
	endpoints := app.Integrations.CloudAccount.Endpoints().WithDefaults()
	return &SessionOutput{Data: SessionOutputData{CoreURL: endpoints.CoreURL}}, nil
}
