package library

import (
	"context"
	"errors"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=save_note_edit.go -destination=mocks/save_note_edit_mock.go -package=mocks

type (
	SaveNoteEditUsecase interface {
		Execute(context.Context, SaveNoteEditInput) (*SaveNoteEditOutput, apperrors.ApplicationError)
	}

	saveNoteEditUsecase struct {
		contextFactory appcontext.Factory
	}

	SaveNoteEditInput struct {
		NoteID string
		Base   NoteText
		Edit   NoteText
	}

	SaveNoteEditOutput struct {
		Data SavedEditOutputData `json:"data"`
	}
)

func NewSaveNoteEditUsecase(contextFactory appcontext.Factory) SaveNoteEditUsecase {
	return &saveNoteEditUsecase{contextFactory: contextFactory}
}

func (u *saveNoteEditUsecase) Execute(ctx context.Context, input SaveNoteEditInput) (*SaveNoteEditOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	now := app.Config.Now()
	var current domain.Note
	note, err := updateNoteText(ctx, app, input.NoteID, func(note *domain.Note) error {
		current = *note
		merged, ok := mergeText(NoteText{Title: note.Title, Body: note.Body}, input.Base, input.Edit)
		if !ok {
			return errBothChanged
		}
		if merged.Title != note.Title || merged.Body != note.Body {
			note.Remember(millis(now))
			note.Title, note.Body = merged.Title, merged.Body
			note.UpdatedAt = millis(now)
		}
		return nil
	})
	if errors.Is(err, errBothChanged) {
		return keepConflictedCopy(ctx, app, current, input.Edit)
	}
	if err != nil {
		return nil, err
	}
	return &SaveNoteEditOutput{Data: SavedEditOutputData{Note: toNoteOutputData(*note)}}, nil
}
