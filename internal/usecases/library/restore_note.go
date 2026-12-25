package library

import (
	"context"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=restore_note.go -destination=mocks/restore_note_mock.go -package=mocks

type (
	RestoreNoteUsecase interface {
		Execute(context.Context, RestoreNoteInput) (*RestoreNoteOutput, apperrors.ApplicationError)
	}

	restoreNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	RestoreNoteInput struct {
		NoteID string
	}

	RestoreNoteOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewRestoreNoteUsecase(contextFactory appcontext.Factory) RestoreNoteUsecase {
	return &restoreNoteUsecase{contextFactory: contextFactory}
}

func (u *restoreNoteUsecase) Execute(ctx context.Context, input RestoreNoteInput) (*RestoreNoteOutput, apperrors.ApplicationError) {
	note, err := mutateNote(ctx, u.contextFactory(), input.NoteID, func(note *domain.Note, now time.Time) apperrors.ApplicationError {
		note.DeletedAt = nil
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &RestoreNoteOutput{Data: toNoteOutputData(*note)}, nil
}
