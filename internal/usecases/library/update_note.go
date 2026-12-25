package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=update_note.go -destination=mocks/update_note_mock.go -package=mocks

type (
	UpdateNoteUsecase interface {
		Execute(context.Context, UpdateNoteInput) (*UpdateNoteOutput, apperrors.ApplicationError)
	}

	updateNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	UpdateNoteInput struct {
		NoteID string
		Title  string
		Body   string
	}

	UpdateNoteOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewUpdateNoteUsecase(contextFactory appcontext.Factory) UpdateNoteUsecase {
	return &updateNoteUsecase{contextFactory: contextFactory}
}

func (u *updateNoteUsecase) Execute(ctx context.Context, input UpdateNoteInput) (*UpdateNoteOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	now := app.Config.Now()
	note, err := updateNoteText(ctx, app, input.NoteID, func(note *domain.Note) error {
		note.Remember(millis(now))
		note.Title, note.Body = input.Title, input.Body
		note.UpdatedAt = millis(now)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &UpdateNoteOutput{Data: toNoteOutputData(*note)}, nil
}
