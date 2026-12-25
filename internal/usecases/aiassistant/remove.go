package aiassistant

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=remove.go -destination=mocks/remove_mock.go -package=mocks

type (
	RemoveUsecase interface {
		Execute(context.Context, RemoveInput) (*RemoveOutput, apperrors.ApplicationError)
	}

	removeUsecase struct {
		contextFactory appcontext.Factory
	}

	RemoveInput struct {
		ProviderID string
	}

	RemoveOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewRemoveUsecase(contextFactory appcontext.Factory) RemoveUsecase {
	return &removeUsecase{contextFactory: contextFactory}
}

func (u *removeUsecase) Execute(ctx context.Context, input RemoveInput) (*RemoveOutput, apperrors.ApplicationError) {
	state, err := u.contextFactory().AI.Remove(input.ProviderID)
	if err != nil {
		return nil, apperrors.Wrap(mappings.AIUnexpectedError, err)
	}
	return &RemoveOutput{Data: toStateOutputData(state)}, nil
}
