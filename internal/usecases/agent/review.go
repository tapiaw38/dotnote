package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=review.go -destination=mocks/review_mock.go -package=mocks

type (
	ReviewUsecase interface {
		Execute(context.Context, ReviewInput) (*ReviewOutput, apperrors.ApplicationError)
	}

	reviewUsecase struct {
		contextFactory appcontext.Factory
	}

	ReviewInput struct {
		ProposalID string
	}

	ReviewOutput struct {
		Data ProposalOutputData `json:"data"`
	}
)

func NewReviewUsecase(contextFactory appcontext.Factory) ReviewUsecase {
	return &reviewUsecase{contextFactory: contextFactory}
}

func (u *reviewUsecase) Execute(ctx context.Context, input ReviewInput) (*ReviewOutput, apperrors.ApplicationError) {
	proposal, err := u.contextFactory().Agent.Review(input.ProposalID)
	if err != nil {
		return nil, engineError(err)
	}
	return &ReviewOutput{Data: toProposalOutputData(proposal)}, nil
}
