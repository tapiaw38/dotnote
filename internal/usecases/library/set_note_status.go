package library

import (
	"context"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=set_note_status.go -destination=mocks/set_note_status_mock.go -package=mocks

type (
	SetNoteStatusUsecase interface {
		Execute(context.Context, SetNoteStatusInput) (*SetNoteStatusOutput, apperrors.ApplicationError)
	}

	setNoteStatusUsecase struct {
		contextFactory appcontext.Factory
	}

	SetNoteStatusInput struct {
		NoteID string
		Status string
	}

	SetNoteStatusOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewSetNoteStatusUsecase(contextFactory appcontext.Factory) SetNoteStatusUsecase {
	return &setNoteStatusUsecase{contextFactory: contextFactory}
}

func (u *setNoteStatusUsecase) Execute(ctx context.Context, input SetNoteStatusInput) (*SetNoteStatusOutput, apperrors.ApplicationError) {
	status := domain.NoteStatus(input.Status)
	if !status.Valid() {
		return nil, apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil)
	}
	note, err := mutateNote(ctx, u.contextFactory(), input.NoteID, func(note *domain.Note, now time.Time) apperrors.ApplicationError {
		note.Status = status
		note.UpdatedAt = millis(now)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &SetNoteStatusOutput{Data: toNoteOutputData(*note)}, nil
}
