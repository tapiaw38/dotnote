package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=rename_notebook.go -destination=mocks/rename_notebook_mock.go -package=mocks

type (
	RenameNotebookUsecase interface {
		Execute(context.Context, RenameNotebookInput) (*RenameNotebookOutput, apperrors.ApplicationError)
	}

	renameNotebookUsecase struct {
		contextFactory appcontext.Factory
	}

	RenameNotebookInput struct {
		NotebookID string
		Name       string
	}

	RenameNotebookOutput struct{}
)

func NewRenameNotebookUsecase(contextFactory appcontext.Factory) RenameNotebookUsecase {
	return &renameNotebookUsecase{contextFactory: contextFactory}
}

func (u *renameNotebookUsecase) Execute(ctx context.Context, input RenameNotebookInput) (*RenameNotebookOutput, apperrors.ApplicationError) {
	err := updateLibrary(ctx, u.contextFactory(), mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		book, err := findNotebook(lib, input.NotebookID)
		if err != nil {
			return err
		}
		book.Name = input.Name
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &RenameNotebookOutput{}, nil
}
