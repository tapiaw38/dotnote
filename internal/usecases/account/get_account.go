package account

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type (
	GetAccountUsecase interface {
		Execute(context.Context, GetAccountInput) (*AccountOutput, apperrors.ApplicationError)
	}

	getAccountUsecase struct{ contextFactory appcontext.Factory }

	GetAccountInput struct{}

	AccountOutput struct {
		Data AccountOutputData `json:"data"`
	}
)

func NewGetAccountUsecase(contextFactory appcontext.Factory) GetAccountUsecase {
	return &getAccountUsecase{contextFactory: contextFactory}
}

func (u *getAccountUsecase) Execute(ctx context.Context, _ GetAccountInput) (*AccountOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if app.Integrations == nil || app.Integrations.CloudAccount == nil {
		return nil, apperrors.NewApplicationError(mappings.AccountServiceUnreachableError, nil)
	}
	if !app.Integrations.CloudAccount.SignedIn() {
		return &AccountOutput{Data: AccountOutputData{Entitlements: []string{}}}, nil
	}
	account, err := app.Integrations.CloudAccount.Account(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	return &AccountOutput{Data: toAccount(account)}, nil
}
