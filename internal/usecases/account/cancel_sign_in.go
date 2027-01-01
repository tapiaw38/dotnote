package account

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type (
	CancelSignInUsecase interface {
		Execute(context.Context, CancelSignInInput) (*SessionOutput, apperrors.ApplicationError)
	}

	cancelSignInUsecase struct{ contextFactory appcontext.Factory }

	CancelSignInInput struct{}
)

func NewCancelSignInUsecase(contextFactory appcontext.Factory) CancelSignInUsecase {
	return &cancelSignInUsecase{contextFactory: contextFactory}
}

func (u *cancelSignInUsecase) Execute(context.Context, CancelSignInInput) (*SessionOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if app.Integrations == nil || app.Integrations.CloudAccount == nil {
		return nil, apperrors.NewApplicationError(mappings.AccountServiceUnreachableError, nil)
	}
	app.Integrations.CloudAccount.CancelSignIn()
	identity, signedIn := app.Integrations.CloudAccount.Current()
	endpoints := app.Integrations.CloudAccount.Endpoints().WithDefaults()
	return &SessionOutput{Data: SessionOutputData{SignedIn: signedIn, User: toIdentity(identity), CoreURL: endpoints.CoreURL}}, nil
}
