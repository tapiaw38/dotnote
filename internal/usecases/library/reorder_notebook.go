package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=reorder_notebook.go -destination=mocks/reorder_notebook_mock.go -package=mocks

type (
	ReorderNotebookUsecase interface {
		Execute(context.Context, ReorderNotebookInput) (*ReorderNotebookOutput, apperrors.ApplicationError)
	}

	reorderNotebookUsecase struct {
		contextFactory appcontext.Factory
	}

	ReorderNotebookInput struct {
		NotebookID string
		ParentID   *string
		BeforeID   *string
		AfterID    *string
	}

	ReorderNotebookOutput struct {
		Data float64 `json:"data"`
	}
)

func NewReorderNotebookUsecase(contextFactory appcontext.Factory) ReorderNotebookUsecase {
	return &reorderNotebookUsecase{contextFactory: contextFactory}
}

func (u *reorderNotebookUsecase) Execute(ctx context.Context, input ReorderNotebookInput) (*ReorderNotebookOutput, apperrors.ApplicationError) {
	var position float64
	err := updateLibrary(ctx, u.contextFactory(), mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		var moveErr apperrors.ApplicationError
		position, moveErr = reorderNotebook(lib, input)
		return moveErr
	})
	if err != nil {
		return nil, err
	}
	return &ReorderNotebookOutput{Data: position}, nil
}
