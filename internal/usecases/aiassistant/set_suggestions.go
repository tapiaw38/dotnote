package aiassistant

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=set_suggestions.go -destination=mocks/set_suggestions_mock.go -package=mocks

type (
	SetSuggestionsUsecase interface {
		Execute(context.Context, SetSuggestionsInput) (*SetSuggestionsOutput, apperrors.ApplicationError)
	}

	setSuggestionsUsecase struct {
		contextFactory appcontext.Factory
	}

	SetSuggestionsInput struct {
		Enabled bool
	}

	SetSuggestionsOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewSetSuggestionsUsecase(contextFactory appcontext.Factory) SetSuggestionsUsecase {
	return &setSuggestionsUsecase{contextFactory: contextFactory}
}

func (u *setSuggestionsUsecase) Execute(ctx context.Context, input SetSuggestionsInput) (*SetSuggestionsOutput, apperrors.ApplicationError) {
	state, err := u.contextFactory().AI.SetSuggestions(input.Enabled)
	if err != nil {
		return nil, apperrors.Wrap(mappings.AIUnexpectedError, err)
	}
	return &SetSuggestionsOutput{Data: toStateOutputData(state)}, nil
}
