package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/google/uuid"
)

//go:generate mockgen -source=duplicate_note.go -destination=mocks/duplicate_note_mock.go -package=mocks

type (
	DuplicateNoteUsecase interface {
		Execute(context.Context, DuplicateNoteInput) (*DuplicateNoteOutput, apperrors.ApplicationError)
	}

	duplicateNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	DuplicateNoteInput struct {
		NoteID string
	}

	DuplicateNoteOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewDuplicateNoteUsecase(contextFactory appcontext.Factory) DuplicateNoteUsecase {
	return &duplicateNoteUsecase{contextFactory: contextFactory}
}

func (u *duplicateNoteUsecase) Execute(ctx context.Context, input DuplicateNoteInput) (*DuplicateNoteOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	now := millis(app.Config.Now())
	var created domain.Note
	err := updateLibrary(ctx, app, mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		note, err := findNote(lib, input.NoteID)
		if err != nil {
			return err
		}
		created = domain.Note{ID: uuid.NewString(), NotebookID: note.NotebookID, Title: titleOrUntitled(note.Title) + " (copy)", Body: note.Body, Tags: append([]string{}, note.Tags...), Status: note.Status, CreatedAt: &now, UpdatedAt: now}
		lib.Notes = append([]domain.Note{created}, lib.Notes...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &DuplicateNoteOutput{Data: toNoteOutputData(created)}, nil
}
