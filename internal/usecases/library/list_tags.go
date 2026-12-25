package library

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=list_tags.go -destination=mocks/list_tags_mock.go -package=mocks

type (
	ListTagsUsecase interface {
		Execute(context.Context, ListTagsInput) (*ListTagsOutput, apperrors.ApplicationError)
	}

	listTagsUsecase struct {
		contextFactory appcontext.Factory
	}

	ListTagsInput struct{}

	ListTagsOutput struct {
		Data []string `json:"data"`
	}
)

func NewListTagsUsecase(contextFactory appcontext.Factory) ListTagsUsecase {
	return &listTagsUsecase{contextFactory: contextFactory}
}

func (u *listTagsUsecase) Execute(ctx context.Context, input ListTagsInput) (*ListTagsOutput, apperrors.ApplicationError) {
	lib, err := loadCurrentLibrary(ctx, u.contextFactory())
	if err != nil {
		return nil, err
	}
	return &ListTagsOutput{Data: activeTags(lib)}, nil
}
