package account

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	StartSignIn  StartSignInUsecase
	PollSignIn   PollSignInUsecase
	CancelSignIn CancelSignInUsecase
	SignOut      SignOutUsecase
	GetSession   GetSessionUsecase
	GetAccount   GetAccountUsecase
	SetEndpoints SetEndpointsUsecase
	CheckStorage CheckStorageUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		StartSignIn:  NewStartSignInUsecase(contextFactory),
		PollSignIn:   NewPollSignInUsecase(contextFactory),
		CancelSignIn: NewCancelSignInUsecase(contextFactory),
		SignOut:      NewSignOutUsecase(contextFactory),
		GetSession:   NewGetSessionUsecase(contextFactory),
		GetAccount:   NewGetAccountUsecase(contextFactory),
		SetEndpoints: NewSetEndpointsUsecase(contextFactory),
		CheckStorage: NewCheckStorageUsecase(contextFactory),
	}
}
