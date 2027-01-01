package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/account"
)

type AccountAPI struct {
	usecases account.Usecases
	access   *profileAccess
}

func newAccountAPI(usecases account.Usecases, access *profileAccess) *AccountAPI {
	return &AccountAPI{usecases: usecases, access: access}
}

func (a *AccountAPI) StartSignIn() (*account.SignInChallengeOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.SignInChallengeOutput, apperrors.ApplicationError) {
		return a.usecases.StartSignIn.Execute(ctx, account.StartSignInInput{})
	})
}

func (a *AccountAPI) PollSignIn() (*account.SignInPollOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.SignInPollOutput, apperrors.ApplicationError) {
		return a.usecases.PollSignIn.Execute(ctx, account.PollSignInInput{})
	})
}

func (a *AccountAPI) CancelSignIn() (*account.SessionOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.SessionOutput, apperrors.ApplicationError) {
		return a.usecases.CancelSignIn.Execute(ctx, account.CancelSignInInput{})
	})
}

func (a *AccountAPI) SignOut() (*account.SessionOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.SessionOutput, apperrors.ApplicationError) {
		return a.usecases.SignOut.Execute(ctx, account.SignOutInput{})
	})
}

func (a *AccountAPI) Session() (*account.SessionOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.SessionOutput, apperrors.ApplicationError) {
		return a.usecases.GetSession.Execute(ctx, account.GetSessionInput{})
	})
}

func (a *AccountAPI) Account() (*account.AccountOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.AccountOutput, apperrors.ApplicationError) {
		return a.usecases.GetAccount.Execute(ctx, account.GetAccountInput{})
	})
}

func (a *AccountAPI) SetEndpoints(request AccountEndpointsRequest) (*account.EndpointsOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.EndpointsOutput, apperrors.ApplicationError) {
		return a.usecases.SetEndpoints.Execute(ctx, account.SetEndpointsInput{CoreURL: request.CoreURL})
	})
}

func (a *AccountAPI) CheckStorage() (*account.StorageCheckOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.StorageCheckOutput, apperrors.ApplicationError) {
		return a.usecases.CheckStorage.Execute(ctx, account.CheckStorageInput{})
	})
}
