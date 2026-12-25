package publish

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=disconnect.go -destination=mocks/disconnect_mock.go -package=mocks

type (
	DisconnectUsecase interface {
		Execute(context.Context, DisconnectInput) (*DisconnectOutput, apperrors.ApplicationError)
	}

	disconnectUsecase struct {
		contextFactory appcontext.Factory
	}

	DisconnectInput struct{}

	DisconnectOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewDisconnectUsecase(contextFactory appcontext.Factory) DisconnectUsecase {
	return &disconnectUsecase{contextFactory: contextFactory}
}

func (u *disconnectUsecase) Execute(ctx context.Context, input DisconnectInput) (*DisconnectOutput, apperrors.ApplicationError) {
	if err := u.contextFactory().Integrations.GitHubSecrets.Delete(secretKey); err != nil {
		return nil, apperrors.NewApplicationError(mappings.PublishDisconnectError, err)
	}
	return &DisconnectOutput{}, nil
}
