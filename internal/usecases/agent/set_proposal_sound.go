package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=set_proposal_sound.go -destination=mocks/set_proposal_sound_mock.go -package=mocks

type (
	SetProposalSoundUsecase interface {
		Execute(context.Context, SetProposalSoundInput) (*SetProposalSoundOutput, apperrors.ApplicationError)
	}

	setProposalSoundUsecase struct {
		contextFactory appcontext.Factory
	}

	SetProposalSoundInput struct {
		Enabled bool
	}

	SetProposalSoundOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewSetProposalSoundUsecase(contextFactory appcontext.Factory) SetProposalSoundUsecase {
	return &setProposalSoundUsecase{contextFactory: contextFactory}
}

func (u *setProposalSoundUsecase) Execute(ctx context.Context, input SetProposalSoundInput) (*SetProposalSoundOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	state, err := app.Agent.MuteProposalSound(!input.Enabled)
	app.Agent.Emit()
	if err != nil {
		return nil, engineError(err)
	}
	return &SetProposalSoundOutput{Data: ToStateOutputData(state)}, nil
}
