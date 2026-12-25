package library

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=index_status.go -destination=mocks/index_status_mock.go -package=mocks

type (
	IndexStatusUsecase interface {
		Execute(context.Context, IndexStatusInput) (*IndexStatusOutput, apperrors.ApplicationError)
	}

	indexStatusUsecase struct {
		contextFactory appcontext.Factory
	}

	IndexStatusInput struct{}

	IndexStatusOutput struct {
		Data string `json:"data"`
	}
)

func NewIndexStatusUsecase(contextFactory appcontext.Factory) IndexStatusUsecase {
	return &indexStatusUsecase{contextFactory: contextFactory}
}

func (u *indexStatusUsecase) Execute(ctx context.Context, input IndexStatusInput) (*IndexStatusOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	message := app.Integrations.IndexStatus.Message()
	if message == "" {
		message = app.Repositories.Library.Notice()
	}
	return &IndexStatusOutput{Data: message}, nil
}
