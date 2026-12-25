package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=update_note_body.go -destination=mocks/update_note_body_mock.go -package=mocks

type (
	UpdateNoteBodyUsecase interface {
		Execute(context.Context, UpdateNoteBodyInput) (*UpdateNoteBodyOutput, apperrors.ApplicationError)
	}

	updateNoteBodyUsecase struct {
		contextFactory appcontext.Factory
	}

	UpdateNoteBodyInput struct {
		NoteID string
		Body   string
	}

	UpdateNoteBodyOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewUpdateNoteBodyUsecase(contextFactory appcontext.Factory) UpdateNoteBodyUsecase {
	return &updateNoteBodyUsecase{contextFactory: contextFactory}
}

func (u *updateNoteBodyUsecase) Execute(ctx context.Context, input UpdateNoteBodyInput) (*UpdateNoteBodyOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	now := app.Config.Now()
	note, err := updateNoteText(ctx, app, input.NoteID, func(note *domain.Note) error {
		if note.Body != input.Body {
			note.Remember(millis(now))
			note.Body = input.Body
			note.UpdatedAt = millis(now)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &UpdateNoteBodyOutput{Data: toNoteOutputData(*note)}, nil
}
