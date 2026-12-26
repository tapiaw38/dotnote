package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/library"
)

//go:generate mockgen -source=accept.go -destination=mocks/accept_mock.go -package=mocks

type (
	AcceptUsecase interface {
		Execute(context.Context, AcceptInput) (*AcceptOutput, apperrors.ApplicationError)
	}

	acceptUsecase struct {
		contextFactory appcontext.Factory
	}

	AcceptInput struct {
		ProposalID string
	}

	AcceptOutput struct {
		Data library.NoteOutputData `json:"data"`
	}
)

func NewAcceptUsecase(contextFactory appcontext.Factory) AcceptUsecase {
	return &acceptUsecase{contextFactory: contextFactory}
}

func (u *acceptUsecase) Execute(ctx context.Context, input AcceptInput) (*AcceptOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	note, err := app.Agent.Accept(input.ProposalID)
	app.Agent.Emit()
	if err != nil {
		return nil, engineError(err)
	}
	return &AcceptOutput{Data: library.ToNoteOutputData(note)}, nil
}
