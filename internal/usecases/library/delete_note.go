package library

import (
	"context"
	"slices"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=delete_note.go -destination=mocks/delete_note_mock.go -package=mocks

type (
	DeleteNoteUsecase interface {
		Execute(context.Context, DeleteNoteInput) (*DeleteNoteOutput, apperrors.ApplicationError)
	}

	deleteNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	DeleteNoteInput struct {
		NoteID string
	}

	DeleteNoteOutput struct{}
)

func NewDeleteNoteUsecase(contextFactory appcontext.Factory) DeleteNoteUsecase {
	return &deleteNoteUsecase{contextFactory: contextFactory}
}

func (u *deleteNoteUsecase) Execute(ctx context.Context, input DeleteNoteInput) (*DeleteNoteOutput, apperrors.ApplicationError) {
	err := updateLibrary(ctx, u.contextFactory(), mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		if _, err := findNote(lib, input.NoteID); err != nil {
			return err
		}
		lib.Notes = slices.DeleteFunc(lib.Notes, func(note domain.Note) bool { return note.ID == input.NoteID })
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &DeleteNoteOutput{}, nil
}
