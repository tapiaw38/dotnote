package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=reorder_notes.go -destination=mocks/reorder_notes_mock.go -package=mocks

type (
	ReorderNotesUsecase interface {
		Execute(context.Context, ReorderNotesInput) (*ReorderNotesOutput, apperrors.ApplicationError)
	}

	reorderNotesUsecase struct {
		contextFactory appcontext.Factory
	}

	ReorderNotesInput struct {
		NoteIDs []string
	}

	ReorderNotesOutput struct{}
)

func NewReorderNotesUsecase(contextFactory appcontext.Factory) ReorderNotesUsecase {
	return &reorderNotesUsecase{contextFactory: contextFactory}
}

func (u *reorderNotesUsecase) Execute(ctx context.Context, input ReorderNotesInput) (*ReorderNotesOutput, apperrors.ApplicationError) {
	err := updateLibrary(ctx, u.contextFactory(), mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		return reorderNotes(lib, input.NoteIDs)
	})
	if err != nil {
		return nil, err
	}
	return &ReorderNotesOutput{}, nil
}
