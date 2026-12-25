package shortcuts

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=get_status.go -destination=mocks/get_status_mock.go -package=mocks

type (
	GetStatusUsecase interface {
		Execute(context.Context, GetStatusInput) (*GetStatusOutput, apperrors.ApplicationError)
	}

	getStatusUsecase struct {
		contextFactory appcontext.Factory
	}

	GetStatusInput struct{}

	GetStatusOutput struct {
		Data StatusOutputData `json:"data"`
	}
)

func NewGetStatusUsecase(contextFactory appcontext.Factory) GetStatusUsecase {
	return &getStatusUsecase{contextFactory: contextFactory}
}

func (u *getStatusUsecase) Execute(ctx context.Context, input GetStatusInput) (*GetStatusOutput, apperrors.ApplicationError) {
	return &GetStatusOutput{Data: toStatusOutputData(u.contextFactory().Integrations.Shortcuts.Status())}, nil
}
