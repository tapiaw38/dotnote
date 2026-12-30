package library

import (
	"context"
	"errors"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=append_note.go -destination=mocks/append_note_mock.go -package=mocks

type (
	AppendNoteUsecase interface {
		Execute(context.Context, AppendNoteInput) (*AppendNoteOutput, apperrors.ApplicationError)
	}
	appendNoteUsecase struct{ contextFactory appcontext.Factory }
	AppendNoteInput   struct {
		NoteID string
		Body   string
	}
	AppendNoteOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

var errAppendEmpty = errors.New("nothing to append")

func NewAppendNoteUsecase(factory appcontext.Factory) AppendNoteUsecase {
	return &appendNoteUsecase{contextFactory: factory}
}

func (u *appendNoteUsecase) Execute(ctx context.Context, input AppendNoteInput) (*AppendNoteOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	now := app.Config.Now()
	var saved domain.Note
	err := app.Repositories.Library.UpdateNoteText(ctx, input.NoteID, now, func(note *domain.Note) error {
		if input.Body == "" {
			saved = note.Clone()
			return errAppendEmpty
		}
		if err := note.AppendBody(input.Body, millis(now)); err != nil {
			return err
		}
		saved = note.Clone()
		return nil
	})
	if errors.Is(err, domain.ErrNoteSizeLimit) {
		return nil, apperrors.NewApplicationError(mappings.NoteSizeInvalidError, nil)
	}
	if err != nil && !errors.Is(err, errAppendEmpty) {
		if errors.Is(err, libraryrepo.ErrNoteNotFound) {
			return nil, apperrors.NewApplicationError(mappings.NoteGetNotFoundError, err)
		}
		return nil, apperrors.NewApplicationError(mappings.NoteUpdateSaveError, err)
	}
	return &AppendNoteOutput{Data: toNoteOutputData(saved)}, nil
}
