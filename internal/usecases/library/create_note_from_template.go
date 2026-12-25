package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=create_note_from_template.go -destination=mocks/create_note_from_template_mock.go -package=mocks

type (
	CreateNoteFromTemplateUsecase interface {
		Execute(context.Context, CreateNoteFromTemplateInput) (*CreateNoteFromTemplateOutput, apperrors.ApplicationError)
	}

	createNoteFromTemplateUsecase struct {
		contextFactory appcontext.Factory
	}

	CreateNoteFromTemplateInput struct {
		TemplateID string
		NotebookID *string
		Tags       []string
		Status     string
	}

	CreateNoteFromTemplateOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewCreateNoteFromTemplateUsecase(contextFactory appcontext.Factory) CreateNoteFromTemplateUsecase {
	return &createNoteFromTemplateUsecase{contextFactory: contextFactory}
}

func (u *createNoteFromTemplateUsecase) Execute(ctx context.Context, input CreateNoteFromTemplateInput) (*CreateNoteFromTemplateOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	now := app.Config.Now()
	var created domain.Note
	err := updateLibrary(ctx, app, mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		template, found := templateByID(app, lib, input.TemplateID)
		if !found {
			return apperrors.NewApplicationError(mappings.TemplateGetNotFoundError, nil)
		}
		draft := template.Draft(domain.TemplateOptions{Notebooks: lib.Notebooks, FallbackNotebook: input.NotebookID, Status: input.Status, Now: now})
		if !draft.Status.Valid() {
			return apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil)
		}
		created = noteFromDraft(draft, input.Tags, template.ID, millis(now))
		lib.EnsureActivity(now)
		lib.Notes = append([]domain.Note{created}, lib.Notes...)
		lib.RecordCreation(now)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &CreateNoteFromTemplateOutput{Data: toNoteOutputData(created)}, nil
}
