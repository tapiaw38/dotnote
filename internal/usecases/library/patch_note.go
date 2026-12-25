package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/utils"
)

//go:generate mockgen -source=patch_note.go -destination=mocks/patch_note_mock.go -package=mocks

type (
	PatchNoteUsecase interface {
		Execute(context.Context, PatchNoteInput) (*PatchNoteOutput, apperrors.ApplicationError)
	}

	patchNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	PatchNoteInput struct {
		NoteID string
		Patch  NotePatch
	}

	PatchNoteOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewPatchNoteUsecase(contextFactory appcontext.Factory) PatchNoteUsecase {
	return &patchNoteUsecase{contextFactory: contextFactory}
}

func (u *patchNoteUsecase) Execute(ctx context.Context, input PatchNoteInput) (*PatchNoteOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	now := app.Config.Now()
	var saved domain.Note
	err := updateLibrary(ctx, app, mappings.NoteUpdateSaveError, func(lib *domain.Library) apperrors.ApplicationError {
		note := lib.NoteByID(input.NoteID)
		if note == nil || note.Trashed() {
			return apperrors.NewApplicationError(mappings.NoteGetNotFoundError, nil)
		}
		if err := input.Patch.validate(lib, *note); err != nil {
			return err
		}
		note.Remember(millis(now))
		input.Patch.apply(note)
		note.UpdatedAt = millis(now)
		if note.CreatedAt == nil {
			note.CreatedAt = utils.Pointer(note.UpdatedAt)
		}
		lib.RecordEdit(note.ID, now)
		saved = note.Clone()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &PatchNoteOutput{Data: toNoteOutputData(saved)}, nil
}
