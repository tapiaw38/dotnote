package aiassistant

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=cancel_suggestion.go -destination=mocks/cancel_suggestion_mock.go -package=mocks

type (
	CancelSuggestionUsecase interface {
		Execute(context.Context, CancelSuggestionInput) (*CancelSuggestionOutput, apperrors.ApplicationError)
	}

	cancelSuggestionUsecase struct {
		contextFactory appcontext.Factory
	}

	CancelSuggestionInput struct {
		SuggestionID string
	}

	CancelSuggestionOutput struct{}
)

func NewCancelSuggestionUsecase(contextFactory appcontext.Factory) CancelSuggestionUsecase {
	return &cancelSuggestionUsecase{contextFactory: contextFactory}
}

func (u *cancelSuggestionUsecase) Execute(ctx context.Context, input CancelSuggestionInput) (*CancelSuggestionOutput, apperrors.ApplicationError) {
	u.contextFactory().AI.CancelSuggestion(input.SuggestionID)
	return &CancelSuggestionOutput{}, nil
}
