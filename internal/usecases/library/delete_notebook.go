package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=delete_notebook.go -destination=mocks/delete_notebook_mock.go -package=mocks

type (
	DeleteNotebookUsecase interface {
		Execute(context.Context, DeleteNotebookInput) (*DeleteNotebookOutput, apperrors.ApplicationError)
	}

	deleteNotebookUsecase struct {
		contextFactory appcontext.Factory
	}

	DeleteNotebookInput struct {
		NotebookID string
	}

	DeleteNotebookOutput struct{}
)

func NewDeleteNotebookUsecase(contextFactory appcontext.Factory) DeleteNotebookUsecase {
	return &deleteNotebookUsecase{contextFactory: contextFactory}
}

func (u *deleteNotebookUsecase) Execute(ctx context.Context, input DeleteNotebookInput) (*DeleteNotebookOutput, apperrors.ApplicationError) {
	err := updateLibrary(ctx, u.contextFactory(), mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		if !lib.HasNotebook(input.NotebookID) {
			return apperrors.NewApplicationError(mappings.NotebookGetNotFoundError, nil)
		}
		removeNotebookTree(lib, input.NotebookID, millis(u.contextFactory().Config.Now()))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &DeleteNotebookOutput{}, nil
}
