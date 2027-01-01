package account

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type (
	StartSignInUsecase interface {
		Execute(context.Context, StartSignInInput) (*SignInChallengeOutput, apperrors.ApplicationError)
	}

	startSignInUsecase struct{ contextFactory appcontext.Factory }

	StartSignInInput struct{}

	SignInChallengeOutput struct {
		Data SignInChallengeOutputData `json:"data"`
	}
)

func NewStartSignInUsecase(contextFactory appcontext.Factory) StartSignInUsecase {
	return &startSignInUsecase{contextFactory: contextFactory}
}

func (u *startSignInUsecase) Execute(ctx context.Context, _ StartSignInInput) (*SignInChallengeOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if app.Integrations == nil || app.Integrations.CloudAccount == nil {
		return nil, apperrors.NewApplicationError(mappings.AccountServiceUnreachableError, nil)
	}
	challenge, err := app.Integrations.CloudAccount.StartSignIn(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	if app.Repositories != nil && app.Repositories.Cloud != nil {
		if err := app.Repositories.Cloud.Save(app.Integrations.CloudAccount.Endpoints()); err != nil {
			app.Integrations.CloudAccount.CancelSignIn()
			return nil, apperrors.NewApplicationError(mappings.AccountSettingsInvalidError, err)
		}
	}
	return &SignInChallengeOutput{Data: SignInChallengeOutputData{UserCode: challenge.UserCode, LinkURL: challenge.LinkURL, Interval: challenge.Interval}}, nil
}
