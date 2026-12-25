package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=set_note_published.go -destination=mocks/set_note_published_mock.go -package=mocks

type (
	SetNotePublishedUsecase interface {
		Execute(context.Context, SetNotePublishedInput) (*SetNotePublishedOutput, apperrors.ApplicationError)
	}

	setNotePublishedUsecase struct {
		contextFactory appcontext.Factory
	}

	SetNotePublishedInput struct {
		NoteID    string
		Published *PublishedFields
	}

	SetNotePublishedOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewSetNotePublishedUsecase(contextFactory appcontext.Factory) SetNotePublishedUsecase {
	return &setNotePublishedUsecase{contextFactory: contextFactory}
}

func (u *setNotePublishedUsecase) Execute(ctx context.Context, input SetNotePublishedInput) (*SetNotePublishedOutput, apperrors.ApplicationError) {
	var saved domain.Note
	err := updateLibrary(ctx, u.contextFactory(), mappings.NoteUpdateSaveError, func(lib *domain.Library) apperrors.ApplicationError {
		note, err := findNote(lib, input.NoteID)
		if err != nil {
			return err
		}
		note.Published = input.Published.toDomain()
		saved = note.Clone()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &SetNotePublishedOutput{Data: toNoteOutputData(saved)}, nil
}
