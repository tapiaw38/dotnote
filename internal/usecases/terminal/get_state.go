package terminal

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=get_state.go -destination=mocks/get_state_mock.go -package=mocks

type (
	GetStateUsecase interface {
		Execute(context.Context, GetStateInput) (*GetStateOutput, apperrors.ApplicationError)
	}
	getStateUsecase struct{ contextFactory appcontext.Factory }
	GetStateInput   struct{}
	GetStateOutput  struct {
		Data StateOutputData `json:"data"`
	}
)

func NewGetStateUsecase(factory appcontext.Factory) GetStateUsecase {
	return &getStateUsecase{contextFactory: factory}
}

func (u *getStateUsecase) Execute(ctx context.Context, input GetStateInput) (*GetStateOutput, apperrors.ApplicationError) {
	enabled, err := u.contextFactory().Repositories.Terminal.Load()
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.TerminalSettingsLoadError, err)
	}
	return &GetStateOutput{Data: StateOutputData{Enabled: enabled}}, nil
}
