package library

import (
	"context"
	"strings"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=set_notebook_icon.go -destination=mocks/set_notebook_icon_mock.go -package=mocks

type (
	SetNotebookIconUsecase interface {
		Execute(context.Context, SetNotebookIconInput) (*SetNotebookIconOutput, apperrors.ApplicationError)
	}

	setNotebookIconUsecase struct {
		contextFactory appcontext.Factory
	}

	SetNotebookIconInput struct {
		NotebookID string
		Icon       *string
	}

	SetNotebookIconOutput struct{}
)

func NewSetNotebookIconUsecase(contextFactory appcontext.Factory) SetNotebookIconUsecase {
	return &setNotebookIconUsecase{contextFactory: contextFactory}
}

func (u *setNotebookIconUsecase) Execute(ctx context.Context, input SetNotebookIconInput) (*SetNotebookIconOutput, apperrors.ApplicationError) {
	err := updateLibrary(ctx, u.contextFactory(), mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		book, err := findNotebook(lib, input.NotebookID)
		if err != nil {
			return err
		}
		book.Icon = input.Icon
		if input.Icon != nil && strings.TrimSpace(*input.Icon) == "" {
			book.Icon = nil
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &SetNotebookIconOutput{}, nil
}
