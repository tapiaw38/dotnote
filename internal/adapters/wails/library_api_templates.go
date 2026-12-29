package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/library"
)

func (a *LibraryAPI) ListTemplates() (*library.ListTemplatesOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.ListTemplatesOutput, apperrors.ApplicationError) {
		return a.usecases.ListTemplates.Execute(ctx, library.ListTemplatesInput{})
	})
}

func (a *LibraryAPI) ListNotebookTemplates() (*library.ListNotebookTemplatesOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.ListNotebookTemplatesOutput, apperrors.ApplicationError) {
		return a.usecases.ListNotebookTemplates.Execute(ctx, library.ListNotebookTemplatesInput{})
	})
}

func (a *LibraryAPI) CreateNotebookFromTemplate(request CreateNotebookFromTemplateRequest) (*library.CreateNotebookFromTemplateOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.CreateNotebookFromTemplateOutput, apperrors.ApplicationError) {
		return a.usecases.CreateNotebookFromTemplate.Execute(ctx, library.CreateNotebookFromTemplateInput{TemplateID: request.TemplateID})
	})
}

func (a *LibraryAPI) SaveTemplate(request SaveTemplateRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.SaveTemplateOutput, apperrors.ApplicationError) {
		return a.usecases.SaveTemplate.Execute(ctx, library.SaveTemplateInput{Template: library.TemplateFields(request)})
	})
	return err
}

func (a *LibraryAPI) DeleteTemplate(request DeleteTemplateRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.DeleteTemplateOutput, apperrors.ApplicationError) {
		return a.usecases.DeleteTemplate.Execute(ctx, library.DeleteTemplateInput{TemplateID: request.TemplateID})
	})
	return err
}
