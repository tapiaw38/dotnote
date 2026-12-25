package library

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=list_notebooks.go -destination=mocks/list_notebooks_mock.go -package=mocks

type (
	ListNotebooksUsecase interface {
		Execute(context.Context, ListNotebooksInput) (*ListNotebooksOutput, apperrors.ApplicationError)
	}

	listNotebooksUsecase struct {
		contextFactory appcontext.Factory
	}

	ListNotebooksInput struct{}

	ListNotebooksOutput struct {
		Data []NotebookOutputData `json:"data"`
	}
)

func NewListNotebooksUsecase(contextFactory appcontext.Factory) ListNotebooksUsecase {
	return &listNotebooksUsecase{contextFactory: contextFactory}
}

func (u *listNotebooksUsecase) Execute(ctx context.Context, input ListNotebooksInput) (*ListNotebooksOutput, apperrors.ApplicationError) {
	lib, err := loadCurrentLibrary(ctx, u.contextFactory())
	if err != nil {
		return nil, err
	}
	return &ListNotebooksOutput{Data: toLibraryOutputData(*lib).Notebooks}, nil
}
