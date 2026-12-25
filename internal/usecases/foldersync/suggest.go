package foldersync

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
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
		NotebookID string
	}

	SuggestOutput struct {
		Data []CandidateOutputData `json:"data"`
	}
)

func NewSuggestUsecase(contextFactory appcontext.Factory) SuggestUsecase {
	return &suggestUsecase{contextFactory: contextFactory}
}

func (u *suggestUsecase) Execute(ctx context.Context, input SuggestInput) (*SuggestOutput, apperrors.ApplicationError) {
	candidates, err := u.contextFactory().FolderSync.Suggest(input.NotebookID)
	if err != nil {
		return nil, engineError(err)
	}
	return &SuggestOutput{Data: toCandidateOutputDataList(candidates)}, nil
}
