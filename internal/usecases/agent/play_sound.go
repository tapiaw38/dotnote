package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=play_sound.go -destination=mocks/play_sound_mock.go -package=mocks

type (
	PlaySoundUsecase interface {
		Execute(context.Context, PlaySoundInput) (*PlaySoundOutput, apperrors.ApplicationError)
	}

	playSoundUsecase struct {
		contextFactory appcontext.Factory
	}

	PlaySoundInput struct {
		Proposal bool
	}

	PlaySoundOutput struct{}
)

func NewPlaySoundUsecase(contextFactory appcontext.Factory) PlaySoundUsecase {
	return &playSoundUsecase{contextFactory: contextFactory}
}

func (u *playSoundUsecase) Execute(ctx context.Context, input PlaySoundInput) (*PlaySoundOutput, apperrors.ApplicationError) {
	u.contextFactory().Agent.PreviewSound(input.Proposal)
	return &PlaySoundOutput{}, nil
}
