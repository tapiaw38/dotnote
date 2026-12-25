package library

import (
	"context"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/utils"
)

//go:generate mockgen -source=trash_note.go -destination=mocks/trash_note_mock.go -package=mocks

type (
	TrashNoteUsecase interface {
		Execute(context.Context, TrashNoteInput) (*TrashNoteOutput, apperrors.ApplicationError)
	}

	trashNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	TrashNoteInput struct {
		NoteID string
	}

	TrashNoteOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewTrashNoteUsecase(contextFactory appcontext.Factory) TrashNoteUsecase {
	return &trashNoteUsecase{contextFactory: contextFactory}
}

func (u *trashNoteUsecase) Execute(ctx context.Context, input TrashNoteInput) (*TrashNoteOutput, apperrors.ApplicationError) {
	note, err := mutateNote(ctx, u.contextFactory(), input.NoteID, func(note *domain.Note, now time.Time) apperrors.ApplicationError {
		if note.DeletedAt == nil {
			note.DeletedAt = utils.Pointer(millis(now))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &TrashNoteOutput{Data: toNoteOutputData(*note)}, nil
}
