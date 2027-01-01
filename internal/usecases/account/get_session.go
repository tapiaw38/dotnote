package account

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

type (
	GetSessionUsecase interface {
		Execute(context.Context, GetSessionInput) (*SessionOutput, apperrors.ApplicationError)
	}

	getSessionUsecase struct{ contextFactory appcontext.Factory }

	GetSessionInput struct{}

	SessionOutput struct {
		Data SessionOutputData `json:"data"`
	}
)

func NewGetSessionUsecase(contextFactory appcontext.Factory) GetSessionUsecase {
	return &getSessionUsecase{contextFactory: contextFactory}
}

func (u *getSessionUsecase) Execute(context.Context, GetSessionInput) (*SessionOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if app.Integrations == nil || app.Integrations.CloudAccount == nil {
		return &SessionOutput{Data: SessionOutputData{}}, nil
	}
	identity, signedIn := app.Integrations.CloudAccount.Current()
	endpoints := app.Integrations.CloudAccount.Endpoints().WithDefaults()
	return &SessionOutput{Data: SessionOutputData{SignedIn: signedIn, User: toIdentity(identity), CoreURL: endpoints.CoreURL}}, nil
}
