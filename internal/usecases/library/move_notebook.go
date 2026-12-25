package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=move_notebook.go -destination=mocks/move_notebook_mock.go -package=mocks

type (
	MoveNotebookUsecase interface {
		Execute(context.Context, MoveNotebookInput) (*MoveNotebookOutput, apperrors.ApplicationError)
	}

	moveNotebookUsecase struct {
		contextFactory appcontext.Factory
	}

	MoveNotebookInput struct {
		NotebookID string
		ParentID   *string
	}

	MoveNotebookOutput struct{}
)

func NewMoveNotebookUsecase(contextFactory appcontext.Factory) MoveNotebookUsecase {
	return &moveNotebookUsecase{contextFactory: contextFactory}
}

func (u *moveNotebookUsecase) Execute(ctx context.Context, input MoveNotebookInput) (*MoveNotebookOutput, apperrors.ApplicationError) {
	err := updateLibrary(ctx, u.contextFactory(), mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		book, err := findNotebook(lib, input.NotebookID)
		if err != nil {
			return err
		}
		if err := requireParent(lib, input.NotebookID, input.ParentID); err != nil {
			return err
		}
		book.ParentID = input.ParentID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &MoveNotebookOutput{}, nil
}
