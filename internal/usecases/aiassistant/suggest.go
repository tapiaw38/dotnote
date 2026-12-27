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
		NoteID  string
		Links   []string
	}

	SuggestOutput struct {
		Data string `json:"data"`
	}
)

func NewSuggestUsecase(contextFactory appcontext.Factory) SuggestUsecase {
	return &suggestUsecase{contextFactory: contextFactory}
}

func (u *suggestUsecase) Execute(ctx context.Context, input SuggestInput) (*SuggestOutput, apperrors.ApplicationError) {
	request := engine.SuggestInput{ID: input.ID, Title: input.Title, Heading: input.Heading, Before: input.Before, After: input.After}
	if input.NoteID != "" {
		request.Linked = linkedNotes(u.contextFactory, input)
	}
	return &SuggestOutput{Data: u.contextFactory().AI.Suggest(request)}, nil
}
