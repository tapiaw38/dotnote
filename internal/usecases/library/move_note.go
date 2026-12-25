package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=move_note.go -destination=mocks/move_note_mock.go -package=mocks

type (
	MoveNoteUsecase interface {
		Execute(context.Context, MoveNoteInput) (*MoveNoteOutput, apperrors.ApplicationError)
	}

	moveNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	MoveNoteInput struct {
		NoteID     string
		NotebookID *string
	}

	MoveNoteOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewMoveNoteUsecase(contextFactory appcontext.Factory) MoveNoteUsecase {
	return &moveNoteUsecase{contextFactory: contextFactory}
}

func (u *moveNoteUsecase) Execute(ctx context.Context, input MoveNoteInput) (*MoveNoteOutput, apperrors.ApplicationError) {
	var saved domain.Note
	err := updateLibrary(ctx, u.contextFactory(), mappings.NoteUpdateSaveError, func(lib *domain.Library) apperrors.ApplicationError {
		note, err := findNote(lib, input.NoteID)
		if err != nil {
			return err
		}
		if err := requireNotebook(lib, input.NotebookID); err != nil {
			return err
		}
		note.MoveTo(input.NotebookID)
		saved = note.Clone()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &MoveNoteOutput{Data: toNoteOutputData(saved)}, nil
}
