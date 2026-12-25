package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=claim.go -destination=mocks/claim_mock.go -package=mocks

type (
	ClaimUsecase interface {
		Execute(context.Context, ClaimInput) (*ClaimOutput, apperrors.ApplicationError)
	}

	claimUsecase struct {
		contextFactory appcontext.Factory
	}

	ClaimInput struct {
		ProposalID string
	}

	ClaimOutput struct {
		Data ProposalOutputData `json:"data"`
	}
)

func NewClaimUsecase(contextFactory appcontext.Factory) ClaimUsecase {
	return &claimUsecase{contextFactory: contextFactory}
}

func (u *claimUsecase) Execute(ctx context.Context, input ClaimInput) (*ClaimOutput, apperrors.ApplicationError) {
	proposal, err := u.contextFactory().Agent.Claim(input.ProposalID)
	if err != nil {
		return nil, engineError(err)
	}
	return &ClaimOutput{Data: toProposalOutputData(proposal)}, nil
}
