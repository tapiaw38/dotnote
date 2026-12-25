package foldersync

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=skip_note.go -destination=mocks/skip_note_mock.go -package=mocks

type (
	SkipNoteUsecase interface {
		Execute(context.Context, SkipNoteInput) (*SkipNoteOutput, apperrors.ApplicationError)
	}

	skipNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	SkipNoteInput struct {
		NotebookID string
		NoteID     string
	}

	SkipNoteOutput struct {
		Data []BindingOutputData `json:"data"`
	}
)

func NewSkipNoteUsecase(contextFactory appcontext.Factory) SkipNoteUsecase {
	return &skipNoteUsecase{contextFactory: contextFactory}
}

func (u *skipNoteUsecase) Execute(ctx context.Context, input SkipNoteInput) (*SkipNoteOutput, apperrors.ApplicationError) {
	bindings, err := u.contextFactory().FolderSync.SkipNote(input.NotebookID, input.NoteID)
	if err != nil {
		return nil, engineError(err)
	}
	return &SkipNoteOutput{Data: toBindingOutputDataList(bindings)}, nil
}
