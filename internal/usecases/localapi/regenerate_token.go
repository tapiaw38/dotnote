package localapi

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=regenerate_token.go -destination=mocks/regenerate_token_mock.go -package=mocks

type (
	RegenerateTokenUsecase interface {
		Execute(context.Context, RegenerateTokenInput) (*RegenerateTokenOutput, apperrors.ApplicationError)
	}

	regenerateTokenUsecase struct {
		contextFactory appcontext.Factory
	}

	RegenerateTokenInput struct{}

	RegenerateTokenOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewRegenerateTokenUsecase(contextFactory appcontext.Factory) RegenerateTokenUsecase {
	return &regenerateTokenUsecase{contextFactory: contextFactory}
}

func (u *regenerateTokenUsecase) Execute(ctx context.Context, input RegenerateTokenInput) (*RegenerateTokenOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if err := storeNewToken(app); err != nil {
		return nil, err
	}
	return &RegenerateTokenOutput{Data: currentState(app)}, nil
}
