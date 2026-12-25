package library

import (
	"context"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=set_note_tags.go -destination=mocks/set_note_tags_mock.go -package=mocks

type (
	SetNoteTagsUsecase interface {
		Execute(context.Context, SetNoteTagsInput) (*SetNoteTagsOutput, apperrors.ApplicationError)
	}

	setNoteTagsUsecase struct {
		contextFactory appcontext.Factory
	}

	SetNoteTagsInput struct {
		NoteID string
		Tags   []string
	}

	SetNoteTagsOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewSetNoteTagsUsecase(contextFactory appcontext.Factory) SetNoteTagsUsecase {
	return &setNoteTagsUsecase{contextFactory: contextFactory}
}

func (u *setNoteTagsUsecase) Execute(ctx context.Context, input SetNoteTagsInput) (*SetNoteTagsOutput, apperrors.ApplicationError) {
	note, err := mutateNote(ctx, u.contextFactory(), input.NoteID, func(note *domain.Note, now time.Time) apperrors.ApplicationError {
		note.Tags = uniqueTags(input.Tags)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &SetNoteTagsOutput{Data: toNoteOutputData(*note)}, nil
}
