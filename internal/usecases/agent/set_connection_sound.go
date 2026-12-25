package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=set_connection_sound.go -destination=mocks/set_connection_sound_mock.go -package=mocks

type (
	SetConnectionSoundUsecase interface {
		Execute(context.Context, SetConnectionSoundInput) (*SetConnectionSoundOutput, apperrors.ApplicationError)
	}

	setConnectionSoundUsecase struct {
		contextFactory appcontext.Factory
	}

	SetConnectionSoundInput struct {
		Enabled bool
	}

	SetConnectionSoundOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewSetConnectionSoundUsecase(contextFactory appcontext.Factory) SetConnectionSoundUsecase {
	return &setConnectionSoundUsecase{contextFactory: contextFactory}
}

func (u *setConnectionSoundUsecase) Execute(ctx context.Context, input SetConnectionSoundInput) (*SetConnectionSoundOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	state, err := app.Agent.MuteConnectionSound(!input.Enabled)
	app.Agent.Emit()
	if err != nil {
		return nil, engineError(err)
	}
	return &SetConnectionSoundOutput{Data: ToStateOutputData(state)}, nil
}
