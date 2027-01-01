package account

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type (
	CheckStorageUsecase interface {
		Execute(context.Context, CheckStorageInput) (*StorageCheckOutput, apperrors.ApplicationError)
	}

	checkStorageUsecase struct{ contextFactory appcontext.Factory }

	CheckStorageInput struct{}

	StorageCheckOutput struct {
		Data StorageCheckOutputData `json:"data"`
	}

	StorageCheckOutputData struct {
		Ready bool `json:"ready"`
	}
)

func NewCheckStorageUsecase(contextFactory appcontext.Factory) CheckStorageUsecase {
	return &checkStorageUsecase{contextFactory: contextFactory}
}

func (u *checkStorageUsecase) Execute(ctx context.Context, _ CheckStorageInput) (*StorageCheckOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if app.Integrations == nil || app.Integrations.CloudAccount == nil || app.Integrations.CloudStore == nil {
		return nil, apperrors.NewApplicationError(mappings.AccountServiceUnreachableError, nil)
	}
	if !app.Integrations.CloudAccount.SignedIn() {
		return nil, apperrors.NewApplicationError(mappings.AccountSessionRequiredError, nil)
	}
	if _, err := app.Integrations.CloudStore.List(ctx, "v1/", ""); err != nil {
		return nil, mapError(err)
	}
	return &StorageCheckOutput{Data: StorageCheckOutputData{Ready: true}}, nil
}
