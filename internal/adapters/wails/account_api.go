package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/account"
)

type AccountAPI struct {
	usecases         account.Usecases
	access           *profileAccess
	onSessionChanged func()
}

func NewAccountAPI(usecases account.Usecases) *AccountAPI {
	return newAccountAPI(usecases, &profileAccess{})
}

func newAccountAPI(usecases account.Usecases, access *profileAccess) *AccountAPI {
	return &AccountAPI{usecases: usecases, access: access}
}

func SetAccountSessionListener(api *AccountAPI, listener func()) {
	if api != nil {
		api.onSessionChanged = listener
	}
}

func (a *AccountAPI) StartSignIn() (*account.SignInChallengeOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.SignInChallengeOutput, apperrors.ApplicationError) {
		return a.usecases.StartSignIn.Execute(ctx, account.StartSignInInput{})
	})
}

func (a *AccountAPI) PollSignIn() (*account.SignInPollOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.SignInPollOutput, apperrors.ApplicationError) {
		out, err := a.usecases.PollSignIn.Execute(ctx, account.PollSignInInput{})
		if err == nil && out != nil && out.Data.SignedIn && a.onSessionChanged != nil {
			a.onSessionChanged()
		}
		return out, err
	})
}

func (a *AccountAPI) CancelSignIn() (*account.SessionOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.SessionOutput, apperrors.ApplicationError) {
		return a.usecases.CancelSignIn.Execute(ctx, account.CancelSignInInput{})
	})
}

func (a *AccountAPI) SignOut() (*account.SessionOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.SessionOutput, apperrors.ApplicationError) {
		out, err := a.usecases.SignOut.Execute(ctx, account.SignOutInput{})
		if err == nil && a.onSessionChanged != nil {
			a.onSessionChanged()
		}
		return out, err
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
		before, err := a.usecases.GetSession.Execute(ctx, account.GetSessionInput{})
		if err != nil {
			return nil, err
		}
		out, err := a.usecases.SetEndpoints.Execute(ctx, account.SetEndpointsInput{CoreURL: request.CoreURL})
		if err == nil && out != nil && before != nil && before.Data.CoreURL != out.Data.CoreURL && a.onSessionChanged != nil {
			a.onSessionChanged()
		}
		return out, err
	})
}

func (a *AccountAPI) CheckStorage() (*account.StorageCheckOutput, error) {
	return respond(a.access, func(ctx context.Context) (*account.StorageCheckOutput, apperrors.ApplicationError) {
		return a.usecases.CheckStorage.Execute(ctx, account.CheckStorageInput{})
	})
}
