package aiassistant

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=set_linked_context.go -destination=mocks/set_linked_context_mock.go -package=mocks

type (
	SetLinkedContextUsecase interface {
		Execute(context.Context, SetLinkedContextInput) (*SetLinkedContextOutput, apperrors.ApplicationError)
	}

	setLinkedContextUsecase struct {
		contextFactory appcontext.Factory
	}

	SetLinkedContextInput struct {
		Enabled bool
	}

	SetLinkedContextOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewSetLinkedContextUsecase(contextFactory appcontext.Factory) SetLinkedContextUsecase {
	return &setLinkedContextUsecase{contextFactory: contextFactory}
}

func (u *setLinkedContextUsecase) Execute(ctx context.Context, input SetLinkedContextInput) (*SetLinkedContextOutput, apperrors.ApplicationError) {
	state, err := u.contextFactory().AI.SetLinkedContext(input.Enabled)
	if err != nil {
		return nil, apperrors.Wrap(mappings.AIUnexpectedError, err)
	}
	return &SetLinkedContextOutput{Data: toStateOutputData(state)}, nil
}
