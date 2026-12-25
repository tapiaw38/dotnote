package aiassistant

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/aiassistant/engine"
)

//go:generate mockgen -source=save.go -destination=mocks/save_mock.go -package=mocks

type (
	SaveUsecase interface {
		Execute(context.Context, SaveInput) (*SaveOutput, apperrors.ApplicationError)
	}

	saveUsecase struct {
		contextFactory appcontext.Factory
	}

	SaveInput struct {
		Provider  string
		Name      string
		URL       string
		Auth      string
		Model     string
		FastModel string
		Key       string
	}

	SaveOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewSaveUsecase(contextFactory appcontext.Factory) SaveUsecase {
	return &saveUsecase{contextFactory: contextFactory}
}

func (u *saveUsecase) Execute(ctx context.Context, input SaveInput) (*SaveOutput, apperrors.ApplicationError) {
	state, err := u.contextFactory().AI.Save(engine.SaveInput(input))
	if err != nil {
		return nil, apperrors.Wrap(mappings.AIUnexpectedError, err)
	}
	return &SaveOutput{Data: toStateOutputData(state)}, nil
}
