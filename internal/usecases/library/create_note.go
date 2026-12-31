package library

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=create_note.go -destination=mocks/create_note_mock.go -package=mocks

type (
	CreateNoteUsecase interface {
		Execute(context.Context, CreateNoteInput) (*CreateNoteOutput, apperrors.ApplicationError)
	}

	createNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	CreateNoteInput struct {
		Note                NoteFields
		UseUnfiledIfMissing bool
	}

	CreateNoteOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewCreateNoteUsecase(contextFactory appcontext.Factory) CreateNoteUsecase {
	return &createNoteUsecase{contextFactory: contextFactory}
}

func (u *createNoteUsecase) Execute(ctx context.Context, input CreateNoteInput) (*CreateNoteOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	note := input.Note.toDomain()
	if !note.Status.Valid() {
		return nil, apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil)
	}
	if err := createNoteWithFallback(ctx, app, &note, input.UseUnfiledIfMissing); err != nil {
		return nil, err
	}
	return &CreateNoteOutput{Data: toNoteOutputData(note)}, nil
}
