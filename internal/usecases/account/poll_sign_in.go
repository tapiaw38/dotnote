package account

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type (
	PollSignInUsecase interface {
		Execute(context.Context, PollSignInInput) (*SignInPollOutput, apperrors.ApplicationError)
	}

	pollSignInUsecase struct{ contextFactory appcontext.Factory }

	PollSignInInput struct{}

	SignInPollOutput struct {
		Data SignInPollOutputData `json:"data"`
	}
)

func NewPollSignInUsecase(contextFactory appcontext.Factory) PollSignInUsecase {
	return &pollSignInUsecase{contextFactory: contextFactory}
}

func (u *pollSignInUsecase) Execute(ctx context.Context, _ PollSignInInput) (*SignInPollOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if app.Integrations == nil || app.Integrations.CloudAccount == nil {
		return nil, apperrors.NewApplicationError(mappings.AccountServiceUnreachableError, nil)
	}
	identity, pending, err := app.Integrations.CloudAccount.PollSignIn(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	endpoints := app.Integrations.CloudAccount.Endpoints().WithDefaults()
	if pending {
		return &SignInPollOutput{Data: SignInPollOutputData{Pending: true, CoreURL: endpoints.CoreURL}}, nil
	}
	return &SignInPollOutput{Data: SignInPollOutputData{SignedIn: true, User: toIdentity(identity), CoreURL: endpoints.CoreURL}}, nil
}
