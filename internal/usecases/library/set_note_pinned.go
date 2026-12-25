package library

import (
	"context"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/utils"
)

//go:generate mockgen -source=set_note_pinned.go -destination=mocks/set_note_pinned_mock.go -package=mocks

type (
	SetNotePinnedUsecase interface {
		Execute(context.Context, SetNotePinnedInput) (*SetNotePinnedOutput, apperrors.ApplicationError)
	}

	setNotePinnedUsecase struct {
		contextFactory appcontext.Factory
	}

	SetNotePinnedInput struct {
		NoteID string
		Pinned bool
	}

	SetNotePinnedOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewSetNotePinnedUsecase(contextFactory appcontext.Factory) SetNotePinnedUsecase {
	return &setNotePinnedUsecase{contextFactory: contextFactory}
}

func (u *setNotePinnedUsecase) Execute(ctx context.Context, input SetNotePinnedInput) (*SetNotePinnedOutput, apperrors.ApplicationError) {
	note, err := mutateNote(ctx, u.contextFactory(), input.NoteID, func(note *domain.Note, now time.Time) apperrors.ApplicationError {
		note.Pinned = nil
		if input.Pinned {
			note.Pinned = utils.Pointer(true)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &SetNotePinnedOutput{Data: toNoteOutputData(*note)}, nil
}
