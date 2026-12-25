package aiassistant

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/aiassistant/engine"
)

//go:generate mockgen -source=suggest.go -destination=mocks/suggest_mock.go -package=mocks

type (
	SuggestUsecase interface {
		Execute(context.Context, SuggestInput) (*SuggestOutput, apperrors.ApplicationError)
	}

	suggestUsecase struct {
		contextFactory appcontext.Factory
	}

	SuggestInput struct {
		ID      string
		Title   string
		Heading string
		Before  string
		After   string
	}

	SuggestOutput struct {
		Data string `json:"data"`
	}
)

func NewSuggestUsecase(contextFactory appcontext.Factory) SuggestUsecase {
	return &suggestUsecase{contextFactory: contextFactory}
}

func (u *suggestUsecase) Execute(ctx context.Context, input SuggestInput) (*SuggestOutput, apperrors.ApplicationError) {
	return &SuggestOutput{Data: u.contextFactory().AI.Suggest(engine.SuggestInput(input))}, nil
}
