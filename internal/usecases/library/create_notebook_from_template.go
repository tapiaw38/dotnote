package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/google/uuid"
)

//go:generate mockgen -source=create_notebook_from_template.go -destination=mocks/create_notebook_from_template_mock.go -package=mocks

type (
	CreateNotebookFromTemplateUsecase interface {
		Execute(context.Context, CreateNotebookFromTemplateInput) (*CreateNotebookFromTemplateOutput, apperrors.ApplicationError)
	}

	createNotebookFromTemplateUsecase struct {
		contextFactory appcontext.Factory
	}

	CreateNotebookFromTemplateInput struct {
		TemplateID string
	}

	CreateNotebookFromTemplateOutput struct {
		Data NotebookOutputData `json:"data"`
	}
)

func NewCreateNotebookFromTemplateUsecase(contextFactory appcontext.Factory) CreateNotebookFromTemplateUsecase {
	return &createNotebookFromTemplateUsecase{contextFactory: contextFactory}
}

func (u *createNotebookFromTemplateUsecase) Execute(ctx context.Context, input CreateNotebookFromTemplateInput) (*CreateNotebookFromTemplateOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	template, found := notebookTemplateByID(app, input.TemplateID)
	if !found {
		return nil, apperrors.NewApplicationError(mappings.NotebookTemplateGetNotFoundError, nil)
	}
	now := app.Config.Now()
	books, notes := template.Instantiate(millis(now), uuid.NewString)
	err := updateLibrary(ctx, app, mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		lib.Notebooks = append(lib.Notebooks, books...)
		lib.EnsureActivity(now)
		lib.Notes = append(notes, lib.Notes...)
		for range notes {
			lib.RecordCreation(now)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &CreateNotebookFromTemplateOutput{Data: toNotebookOutputData(books[0])}, nil
}
