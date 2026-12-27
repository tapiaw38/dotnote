package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=add_notebook.go -destination=mocks/add_notebook_mock.go -package=mocks

type (
	AddNotebookUsecase interface {
		Execute(context.Context, AddNotebookInput) (*AddNotebookOutput, apperrors.ApplicationError)
	}

	addNotebookUsecase struct {
		contextFactory appcontext.Factory
	}

	AddNotebookInput struct {
		Notebook NotebookFields
	}

	AddNotebookOutput struct{}
)

func NewAddNotebookUsecase(contextFactory appcontext.Factory) AddNotebookUsecase {
	return &addNotebookUsecase{contextFactory: contextFactory}
}

func (u *addNotebookUsecase) Execute(ctx context.Context, input AddNotebookInput) (*AddNotebookOutput, apperrors.ApplicationError) {
	err := updateLibrary(ctx, u.contextFactory(), mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		switch err := lib.AddNotebook(input.Notebook.toDomain()); err {
		case nil:
			return nil
		case domain.ErrNotebookIDTaken:
			return apperrors.NewApplicationError(mappings.NotebookCreateConflictError, nil)
		case domain.ErrNotebookParentMissing:
			return apperrors.NewApplicationError(mappings.NotebookParentNotFoundError, nil)
		default:
			return apperrors.NewApplicationError(mappings.LibrarySaveError, err)
		}
	})
	if err != nil {
		return nil, err
	}
	return &AddNotebookOutput{}, nil
}
