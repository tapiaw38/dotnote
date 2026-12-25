package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=finish.go -destination=mocks/finish_mock.go -package=mocks

type (
	FinishUsecase interface {
		Execute(context.Context, FinishInput) (*FinishOutput, apperrors.ApplicationError)
	}

	finishUsecase struct {
		contextFactory appcontext.Factory
	}

	FinishInput struct {
		ProposalID string
		Outcome    string
		NoteID     string
	}

	FinishOutput struct{}
)

func NewFinishUsecase(contextFactory appcontext.Factory) FinishUsecase {
	return &finishUsecase{contextFactory: contextFactory}
}

func (u *finishUsecase) Execute(ctx context.Context, input FinishInput) (*FinishOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	err := app.Agent.Finish(input.ProposalID, input.Outcome, input.NoteID)
	app.Agent.Emit()
	if err != nil {
		return nil, engineError(err)
	}
	return &FinishOutput{}, nil
}
