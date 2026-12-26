package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=reject.go -destination=mocks/reject_mock.go -package=mocks

type (
	RejectUsecase interface {
		Execute(context.Context, RejectInput) (*RejectOutput, apperrors.ApplicationError)
	}

	rejectUsecase struct {
		contextFactory appcontext.Factory
	}

	RejectInput struct {
		ProposalID string
	}

	RejectOutput struct{}
)

func NewRejectUsecase(contextFactory appcontext.Factory) RejectUsecase {
	return &rejectUsecase{contextFactory: contextFactory}
}

func (u *rejectUsecase) Execute(ctx context.Context, input RejectInput) (*RejectOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	err := app.Agent.Reject(input.ProposalID)
	app.Agent.Emit()
	if err != nil {
		return nil, engineError(err)
	}
	return &RejectOutput{}, nil
}
