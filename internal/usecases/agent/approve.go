package agent

import (
	"context"

	"dotnote/internal/usecases/foldersync"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=approve.go -destination=mocks/approve_mock.go -package=mocks

type (
	ApproveUsecase interface {
		Execute(context.Context, ApproveInput) (*ApproveOutput, apperrors.ApplicationError)
	}

	approveUsecase struct {
		contextFactory appcontext.Factory
	}

	ApproveInput struct {
		ProposalID string
	}

	ApproveOutput struct {
		Data foldersync.LinkResultOutputData `json:"data"`
	}
)

func NewApproveUsecase(contextFactory appcontext.Factory) ApproveUsecase {
	return &approveUsecase{contextFactory: contextFactory}
}

func (u *approveUsecase) Execute(ctx context.Context, input ApproveInput) (*ApproveOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	result, err := app.Agent.Approve(input.ProposalID)
	app.Agent.Emit()
	if err != nil {
		return nil, engineError(err)
	}
	return &ApproveOutput{Data: foldersync.ToLinkResultOutputData(result)}, nil
}
