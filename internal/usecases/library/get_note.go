package library

import (
	"context"

	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=get_note.go -destination=mocks/get_note_mock.go -package=mocks

type (
	GetNoteUsecase interface {
		Execute(context.Context, GetNoteInput) (*GetNoteOutput, apperrors.ApplicationError)
	}

	getNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	GetNoteInput struct {
		NoteID string
	}

	GetNoteOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewGetNoteUsecase(contextFactory appcontext.Factory) GetNoteUsecase {
	return &getNoteUsecase{contextFactory: contextFactory}
}

func (u *getNoteUsecase) Execute(ctx context.Context, input GetNoteInput) (*GetNoteOutput, apperrors.ApplicationError) {
	note, err := u.contextFactory().Repositories.Library.GetNote(ctx, libraryRepo.GetNoteFilterOptions{ID: input.NoteID})
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.NoteGetQueryError, err)
	}
	if note == nil {
		return nil, apperrors.NewApplicationError(mappings.NoteGetNotFoundError, nil)
	}
	return &GetNoteOutput{Data: toNoteOutputData(*note)}, nil
}
