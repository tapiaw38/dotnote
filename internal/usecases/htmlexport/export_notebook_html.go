package htmlexport

import (
	"context"
	"path/filepath"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=export_notebook_html.go -destination=mocks/export_notebook_html_mock.go -package=mocks

type (
	ExportNotebookHTMLUsecase interface {
		Execute(context.Context, ExportNotebookHTMLInput) (*ExportNotebookHTMLOutput, apperrors.ApplicationError)
	}

	exportNotebookHTMLUsecase struct {
		contextFactory appcontext.Factory
	}

	ExportNotebookHTMLInput struct {
		Folder string
		Pages  []Page
	}

	ExportNotebookHTMLOutput struct {
		Data int `json:"data"`
	}
)

func NewExportNotebookHTMLUsecase(contextFactory appcontext.Factory) ExportNotebookHTMLUsecase {
	return &exportNotebookHTMLUsecase{contextFactory: contextFactory}
}

func (u *exportNotebookHTMLUsecase) Execute(ctx context.Context, input ExportNotebookHTMLInput) (*ExportNotebookHTMLOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if len(input.Pages) == 0 {
		return nil, apperrors.NewApplicationError(mappings.ExportEmptyError, nil)
	}
	assignFilenames(input.Pages)
	for _, page := range input.Pages {
		rendered, err := render(app, page, input.Pages)
		if err != nil {
			return nil, err
		}
		name := safeFilename(page.Filename, safeFilename(page.Title, page.ID))
		if err := write(app, filepath.Join(input.Folder, name), rendered); err != nil {
			return nil, err
		}
	}
	return &ExportNotebookHTMLOutput{Data: len(input.Pages)}, nil
}
